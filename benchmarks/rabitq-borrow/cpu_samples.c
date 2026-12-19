#define _GNU_SOURCE
#include <errno.h>
#include <link.h>
#include <signal.h>
#include <stdint.h>
#include <stdio.h>
#include <string.h>
#include <sys/time.h>
#include <time.h>
#include <ucontext.h>
static volatile sig_atomic_t histogram[1048576], outside;
static uintptr_t base;
static timer_t timer;
static int method;
static int find_main(struct dl_phdr_info *info, size_t size, void *out) {
    if (info->dlpi_name[0]) return 0;
    base=info->dlpi_addr; return 1;
}
static void sample(int sig, siginfo_t *info, void *ctx) {
    uintptr_t ip=(uintptr_t)((ucontext_t *)ctx)->uc_mcontext.gregs[REG_RIP];
    if (ip>=base && ip-base<sizeof(histogram)/sizeof(*histogram)) histogram[ip-base]++;
    else outside++;
}
__attribute__((constructor)) static void start(void) {
    dl_iterate_phdr(find_main, NULL);
    struct sigaction a={.sa_sigaction=sample,.sa_flags=SA_SIGINFO|SA_RESTART};
    sigemptyset(&a.sa_mask);
    if(sigaction(SIGPROF,&a,NULL)) {perror("sigaction");return;}
    struct sigevent sev={.sigev_notify=SIGEV_SIGNAL,.sigev_signo=SIGPROF};
    struct itimerspec s={{0,701009},{0,701009}};
    int timer_error;
    if(!timer_create(CLOCK_THREAD_CPUTIME_ID,&sev,&timer)) {
        if(!timer_settime(timer,0,&s,NULL)) {method=1;return;}
        timer_error=errno;
        timer_delete(timer);
    } else {
        timer_error=errno;
    }
    struct itimerval it={{0,1000},{0,1000}};
    if(!setitimer(ITIMER_PROF,&it,NULL)) {method=2;return;}
    int fallback_error=errno;
    errno=timer_error;
    perror("thread CPU timer");
    errno=fallback_error;
    perror("setitimer");
}
__attribute__((destructor)) static void finish(void) {
    if(method==1) timer_delete(timer);
    if(method==2) {struct itimerval it={0};setitimer(ITIMER_PROF,&it,NULL);}
    fprintf(stderr,"method %d outside %d\n",method,(int)outside);
    for(unsigned i=0;i<sizeof(histogram)/sizeof(*histogram);i++)
        if(histogram[i]) fprintf(stderr,"%x %d\n",i,(int)histogram[i]);
}
