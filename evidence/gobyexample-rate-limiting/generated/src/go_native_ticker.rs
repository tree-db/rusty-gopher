use std::{
    io::{self, Write},
    sync::{Arc, Condvar, Mutex},
    thread,
    time::{Duration, Instant, SystemTime, UNIX_EPOCH},
};

const BILLION: i128=1_000_000_000;

#[derive(Clone,Copy,Debug,PartialEq,Eq)]
enum Ready {
    Tick(Instant),
    Done(bool),
}

struct Schedule {
    next: Option<Instant>,
    done: Option<bool>,
    acknowledged: bool,
}

impl Schedule {
    fn offer(&mut self,now:Instant,period:Duration)->Option<Ready>{
        if let Some(done)=self.done.take(){
            self.acknowledged=true;
            return Some(Ready::Done(done));
        }
        let scheduled=self.next?;
        if scheduled>now{return None;}
        // Go's periodic timer retains the first pending eligible deadline
        // and advances to the first phase boundary strictly beyond now.
        // Never build a backlog of missed sends to a slow receiver.
        let delay=now.duration_since(scheduled).as_nanos();
        let until=period.as_nanos()-delay%period.as_nanos();
        self.next=now.checked_add(Duration::from_nanos(u64::try_from(until).expect("proved ticker period")));
        Some(Ready::Tick(scheduled))
    }

    fn stop(&mut self) { self.next=None; }
}

struct Gate {
    state:Mutex<Schedule>,
    changed:Condvar,
    period:Duration,
    boot:Instant,
}

impl Gate {
    fn receive(&self)->Ready{
        let mut state=self.state.lock().expect("ticker state");
        loop {
            let now=Instant::now();
            if let Some(next)=state.offer(now,self.period){
                if matches!(next,Ready::Done(_)){self.changed.notify_all();}
                return next;
            }
            state=if let Some(when)=state.next {
                self.changed.wait_timeout(state,when.saturating_duration_since(now)).expect("tick deadline").0
            } else {
                self.changed.wait(state).expect("done rendezvous")
            };
        }
    }

    fn stop(&self){
        self.state.lock().expect("ticker stop").stop();
        self.changed.notify_all();
    }

    fn send_done(&self,value:bool){
        let mut state=self.state.lock().expect("done send");
        assert!(state.next.is_none() && state.done.is_none() && !state.acknowledged);
        state.done=Some(value);
        self.changed.notify_all();
        while !state.acknowledged{
            state=self.changed.wait(state).expect("done handoff");
        }
    }
}

pub(crate) struct Ticker(Arc<Gate>);

impl Ticker {
    pub(crate) fn new(period:u64)->Self{
        let boot=Instant::now();
        let period=Duration::from_nanos(period);
        let first=Instant::now().checked_add(period).expect("bounded ticker deadline");
        Self(Arc::new(Gate{
            state:Mutex::new(Schedule{next:Some(first),done:None,acknowledged:false}),
            changed:Condvar::new(),period,boot,
        }))
    }

    pub(crate) fn spawn_receiver(&self,label:&[u8],pause:u64){
        let g=Arc::clone(&self.0);
        let label=label.to_vec();
        let reader=thread::spawn(move || {
            while let Ready::Tick(deadline)=g.receive(){
                // Equivalent to Go's sendTime clock adjusted backward by
                // timer delivery lateness to the scheduled monotonic phase.
                // Both clocks are real; there is no precomputed transcript.
                let wall_ns=correlate_deadline(deadline,ClockBracket::live).unwrap_or_else(|reason|{
                    let _=io::stdout().flush();
                    eprintln!("unsupported ticker clock correlation: {reason}");
                    std::process::exit(2)
                });
                let monotonic=deadline.duration_since(g.boot).as_nanos();
                let data=tick_line(&label,wall_ns,monotonic);
                let mut stdout=io::stdout().lock();
                let _=stdout.write_all(&data);
                let _=stdout.flush();
                drop(stdout);
                if pause!=0{thread::sleep(Duration::from_nanos(pause));}
            }
        });
        // No Go goroutine remains observable after receiving the done
        // value. Main can exit normally without a side-effecting join.
        drop(reader);
    }

    pub(crate) fn stop(&self){self.0.stop();}
    pub(crate) fn send_done(&self,value:bool){self.0.send_done(value);}
}

const MAX_BRACKET: Duration=Duration::from_micros(200);
const RETRY_WINDOW: Duration=Duration::from_millis(20);
const ATTEMPTS: usize=8;

struct ClockBracket {
    before:Instant,
    wall_ns:i128,
    after:Instant,
}

impl ClockBracket {
    fn live()->Self{
        let before=Instant::now();
        let wall=SystemTime::now();
        let after=Instant::now();
        let wall_ns=match wall.duration_since(UNIX_EPOCH){
            Ok(d)=>d.as_nanos() as i128,
            Err(e)=>-(e.duration().as_nanos() as i128),
        };
        Self{before,wall_ns,after}
    }

    fn deadline_wall(&self,deadline:Instant)->Option<i128>{
        let width=self.after.checked_duration_since(self.before)?;
        if width>MAX_BRACKET || self.before<deadline{return None;}
        // The realtime read happened somewhere inside the monotonic
        // interval. Its midpoint bounds correlation uncertainty by
        // half the bracket, rather than charging preemption to the tick.
        let at=self.before.checked_add(width/2)?;
        let translate=i128::try_from(at.checked_duration_since(deadline)?.as_nanos()).ok()?;
        self.wall_ns.checked_sub(translate)
    }
}

fn correlate_deadline(
    deadline:Instant, mut sample:impl FnMut()->ClockBracket,
)->Result<i128,&'static str>{
    let mut origin=None;
    for _ in 0..ATTEMPTS{
        let observed=sample();
        let first=*origin.get_or_insert(observed.before);
        let elapsed=observed.after.checked_duration_since(first).ok_or("reversed monotonic sample")?;
        if elapsed>RETRY_WINDOW{return Err("narrow sample did not fit the retry window");}
        if let Some(value)=observed.deadline_wall(deadline){return Ok(value);}
    }
    Err("no narrow monotonic bracket in bounded attempts")
}

// Same civil conversion as the scoped Epoch runtime (March-based 400-year
// cycles), here applied to the selected local zone's Unix wall seconds.
fn civil(days:i64)->(i64,i64,i64){
    let z=days+719_468;
    let era=z.div_euclid(146_097);
    let d=z.rem_euclid(146_097);
    let y=(d-d/1_460+d/36_524-d/146_096)/365;
    let doy=d-(365*y+y/4-y/100);
    let march_month=(5*doy+2)/153;
    let m=march_month+if march_month<10{3}else{-9};
    (era*400+y+if m<=2{1}else{0},m,doy-(153*march_month+2)/5+1)
}

fn tick_line(label:&[u8],ns:i128,mono:u128)->Vec<u8>{
    let sec=i64::try_from(ns.div_euclid(BILLION)).unwrap_or_else(|_|unsupported_calendar());
    // Go's packed monotonic wall window is [1885, 2157). A real ticker
    // outside it is not qualified to produce the monotonic String suffix.
    if !(-2_682_288_000..(-2_682_288_000+(1i64<<33))).contains(&sec){unsupported_calendar();}
    let (offset,zone)=crate::go_local_switch_clock::ticker_zone(sec);
    tick_text(label,ns,mono,offset,zone)
}

fn unsupported_calendar()->!{
    eprintln!("unsupported ticker calendar: wall time outside the stock monotonic window");
    std::process::exit(2)
}

fn tick_text(label:&[u8],ns:i128,mono:u128,offset:i32,zone:&[u8])->Vec<u8>{
    let local=ns.div_euclid(BILLION) as i64+i64::from(offset);
    let (y,m,d)=civil(local.div_euclid(86400));
    let t=local.rem_euclid(86400);
    let mut data=Vec::with_capacity(label.len()+72);
    data.extend_from_slice(label);
    write!(&mut data," {y:04}-{m:02}-{d:02} {:02}:{:02}:{:02}",t/3600,t/60%60,t%60).unwrap();
    let mut fraction=ns.rem_euclid(BILLION);
    if fraction!=0{
        let mut digits=9;
        while fraction%10==0{fraction/=10;digits-=1;}
        write!(&mut data,".{fraction:0digits$}").unwrap();
    }
    let minutes=offset/60;
    let sign=if minutes<0{'-'}else{'+'};
    let a=minutes.unsigned_abs();
    write!(&mut data," {sign}{:02}{:02} ",a/60,a%60).unwrap();
    data.extend_from_slice(zone);
    writeln!(&mut data," m=+{}.{:09}",mono/(BILLION as u128),mono%(BILLION as u128)).unwrap();
    data
}

#[cfg(test)]
mod tests{
    use super::*;

    #[test]
    fn deadlines_coalesce_and_stop_revokes_unaccepted_tick(){
        let zero=Instant::now();
        let ms=|n|Duration::from_millis(n);
        let period=ms(10);
        let mut s=Schedule{next:Some(zero+ms(10)),done:None,acknowledged:false};
        assert_eq!(s.offer(zero+ms(9),period),None);
        assert_eq!(s.offer(zero+ms(32),period),Some(Ready::Tick(zero+ms(10))));
        assert_eq!(s.next,Some(zero+ms(40)));
        assert_eq!(s.offer(zero+ms(39),period),None);
        assert_eq!(s.offer(zero+ms(40),period),Some(Ready::Tick(zero+ms(40))));
        s.stop();
        assert_eq!(s.offer(zero+ms(99),period),None);
        assert!(!s.acknowledged);
        s.done=Some(false);
        assert_eq!(s.offer(zero+ms(100),period),Some(Ready::Done(false)));
        assert!(s.acknowledged);
    }

    #[test]
    fn done_send_waits_for_real_receiver(){
        use std::sync::mpsc::{channel,RecvTimeoutError};
        let t=Ticker::new(10_000_000);
        t.stop();
        let sending=Arc::clone(&t.0);
        let (seen,sent)=channel();
        let sender=thread::spawn(move||{sending.send_done(false);seen.send(()).unwrap();});
        let bounds=Duration::from_secs(2);
        let start=Instant::now();
        // Wait for the actual send to arrive before checking it remains
        // blocked. The end of the test consumes the real rendezvous.
        loop{
            let state=t.0.state.lock().unwrap();
            if state.done==Some(false){break}
            assert!(start.elapsed()<bounds,"done did not reach the rendezvous");
            drop(state);
            thread::yield_now();
        }
        let pre=sent.recv_timeout(Duration::from_millis(25));
        assert_eq!(t.0.receive(),Ready::Done(false));
        assert_eq!(pre,Err(RecvTimeoutError::Timeout));
        assert_eq!(sent.recv_timeout(bounds),Ok(()));
        sender.join().unwrap();
    }

    #[test]
    fn wide_sample_is_retried_and_midpoint_recovers_the_deadline(){
        let start=Instant::now();
        let micros=|us|start+Duration::from_micros(us);
        let nominal=micros(10_000);
        let samples=[
            // Wall was read immediately after 'before'; a preemption
            // delayed 'after' by 7 ms. Endpoint pairing is wrong here.
            ClockBracket{before:micros(12_000),wall_ns:1_012_000_000,after:micros(19_000)},
            ClockBracket{before:micros(20_000),wall_ns:1_020_040_000,after:micros(20_080)},
        ];
        assert_eq!(samples[0].deadline_wall(nominal),None);
        assert_eq!(samples[1].deadline_wall(nominal),Some(1_010_000_000));
        let mut observed=samples.into_iter();
        assert_eq!(correlate_deadline(nominal,||observed.next().expect("samples")),Ok(1_010_000_000));
        assert!(observed.next().is_none());
    }

    #[test]
    fn clock_correlation_refuses_bounded_starvation(){
        let start=Instant::now();
        let micros=|us|start+Duration::from_micros(us);
        let nominal=micros(10_000);
        let mut attempts=0;
        let result=correlate_deadline(nominal,||{
            attempts+=1;
            let due=11_000+1000*(attempts as u64);
            ClockBracket{before:micros(due),wall_ns:1_000_000_000,after:micros(due+500)}
        });
        assert_eq!(result,Err("no narrow monotonic bracket in bounded attempts"));
        assert_eq!(attempts,ATTEMPTS);
        let mut attempts=0;
        let result=correlate_deadline(nominal,||{
            attempts+=1;
            if attempts==1{
                ClockBracket{before:micros(11_000),wall_ns:1_011_000_000,after:micros(12_000)}
            }else{
                ClockBracket{before:micros(31_001),wall_ns:1_031_001_000,after:micros(31_001)}
            }
        });
        assert_eq!(result,Err("narrow sample did not fit the retry window"));
        assert_eq!(attempts,2);
    }

    #[test]
    fn clock_text_uses_full_local_zone_and_monotonic_fraction(){
        let line=tick_text(b"raw\xff",(-1i128)*BILLION+543_210_000,1_002_003_004,20_700,b"+0545");
        assert_eq!(line.as_slice(),b"raw\xff 1970-01-01 05:44:59.54321 +0545 +0545 m=+1.002003004\n");
        let line=tick_text(b"",0,500_000_000,-36_000,b"HST");
        assert_eq!(line.as_slice(),b" 1969-12-31 14:00:00 -1000 HST m=+0.500000000\n");
    }
}

// Shares the normal Go ticker's phase-based, coalescing timer. Token-channel
// backpressure is implemented by the emitted bounded synchronous channel.
impl Ticker {
    pub(crate) fn rate_wait(&self) {
        assert!(matches!(self.0.receive(), Ready::Tick(_)));
    }
}

// Go's Linux amd64 runtime/time_linux_amd64.s reads CLOCK_REALTIME first,
// then CLOCK_MONOTONIC. A scheduler pause between reads is possible and
// must not be assigned to the realtime component, subtracted from the
// monotonic component, retried, or midpoint-corrected (ticker deadlines
// have a different contract). Keep those reads as two distinct statements.
fn rate_now(
    boot: Instant,
    wall: impl FnOnce() -> SystemTime,
    mono: impl FnOnce() -> Instant,
) -> (i128, u128) {
    let wall = wall();
    let mono = mono();
    let wall_ns = match wall.duration_since(UNIX_EPOCH) {
        Ok(d) => d.as_nanos() as i128,
        Err(e) => -(e.duration().as_nanos() as i128),
    };
    (wall_ns, mono.duration_since(boot).as_nanos())
}

pub(crate) fn rate_print(label: &[u8], item: i64, boot: Instant) {
    let (wall_ns, monotonic) = rate_now(boot, SystemTime::now, Instant::now);
    let mut prefix = label.to_vec();
    write!(&mut prefix, " {item}").unwrap();
    let line = tick_line(&prefix, wall_ns, monotonic);
    let mut stdout = io::stdout().lock();
    let _ = stdout.write_all(&line);
}

#[cfg(test)]
mod rate_time_tests {
    use super::*;
    use std::cell::Cell;

    #[test]
    fn a_preemption_gap_belongs_only_to_the_later_monotonic_read() {
        let boot = Instant::now();
        let elapsed_ms = Cell::new(8);
        let read_count = Cell::new(0);
        let (wall_ns, mono_ns) = rate_now(
            boot,
            || {
                assert_eq!(read_count.replace(1), 0, "realtime must be sampled first");
                let wall = UNIX_EPOCH + Duration::from_millis(elapsed_ms.get());
                elapsed_ms.set(elapsed_ms.get() + 100); // deterministic preemption
                wall
            },
            || {
                assert_eq!(read_count.replace(2), 1, "monotonic must be sampled last");
                boot + Duration::from_millis(elapsed_ms.get())
            },
        );
        assert_eq!(read_count.get(), 2, "don't retry or add clock reads");
        assert_eq!((wall_ns, mono_ns), (8_000_000, 108_000_000));
    }
}
