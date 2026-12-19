package compiler

import (
	"fmt"
	"strings"
)

const fixedCPUPoolProfileReason = "fixed CPU worker pool requires stock Go 1.26.3 and empty GOFLAGS, GOEXPERIMENT and GOCOMPILEDEBUG"

type fixedCPUPoolEmission struct {
	fixedCPUPool
}

func (c *Compiler) collectFixedCPUPool() {
	// Keep test/package variants, the readable surface, and the existing
	// command adapter outside this proof. No adapter import is globally added.
	if len(c.pkgs) != 1 || c.timedWorker != nil || c.rustLayout != nil {
		return
	}
	for key, p := range c.pkgs {
		if c.testOnly[key] {
			return
		}
		plan, ok := bindFixedCPUPool(c, p)
		if !ok {
			return
		}
		f := c.fs.File(plan.runDecl.Pos())
		if f == nil || strings.HasSuffix(f.Name(), "_test.go") {
			return
		}
		c.workerStockProfile(plan.runDecl, fixedCPUPoolProfileReason)
		c.fixedCPUPool = &fixedCPUPoolEmission{plan}
		c.usesWorkerPoolQueue = true
	}
}

func (q fixedCPUPoolEmission) render(c *Compiler) string {
	run := c.readableName(q.run, q.run.Name())
	work := c.readableName(q.work.function, q.work.function.Name())
	// Every phase drains K unique results before it submits another job.
	// The same existing checked queue therefore has room on every send.
	// There is no observable work after a worker's send, except the next
	// receive. Final close wakes all idle workers, and the scope joins every
	// worker before returning the result array. No result sender is retained.
	// The fallible OS spawn is before any submissions. If it fails, close
	// the empty job queue before unwinding so already-started workers don't
	// block the scope's join while waiting for work that can't arrive.
	return fmt.Sprintf(`pub fn %s() -> [u64; %d] {
    let mut _g_results_by_id = [0u64; %d];
    let _g_jobs = crate::go_worker_queue::Queue::<usize>::new(%d);
    let _g_results = crate::go_worker_queue::Queue::<(usize, u64)>::new(%d);
    std::thread::scope(|_g_scope| {
        for _ in 0usize..%d {
            let (_g_in, _g_out) = (&_g_jobs, &_g_results);
            let _g_spawn = std::thread::Builder::new().spawn_scoped(_g_scope, move || {
                while let Some(_g_id) = _g_in.recv() {
                    _g_out.send_with_proved_room((_g_id, %s(_g_id as u64)));
                }
            });
            if let Err(_g_err) = _g_spawn {
                _g_jobs.close();
                panic!("could not start fixed CPU worker: {_g_err}");
            }
        }
        for _g_batch in 0usize..%d {
            for _g_slot in 0usize..%d {
                _g_jobs.send_with_proved_room(_g_batch * %d + _g_slot);
            }
            for _ in 0usize..%d {
                let (_g_id, _g_value) = _g_results.recv().expect("one result per proved job");
                _g_results_by_id[_g_id] = _g_value;
            }
        }
        _g_jobs.close();
    });
    _g_results_by_id
}
`, run, q.batches*q.jobs, q.batches*q.jobs, q.capIn, q.capOut, q.workers, work,
		q.batches, q.jobs, q.jobs, q.jobs)
}
