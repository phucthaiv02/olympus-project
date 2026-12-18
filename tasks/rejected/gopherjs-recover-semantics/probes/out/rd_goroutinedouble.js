goroutine double g2
/probes/rd_goroutinedouble/main.go.3433946845:1855
        throw err;
        ^

Error: g1
    at $callDeferred (/probes/rd_goroutinedouble/goroutines.js:59:27)
    at Object.main·func1 [as $blk] (/probes/rd_goroutinedouble/main.go.3433946845:24701:72)
    at fun (/probes/rd_goroutinedouble/goroutines.js:140:40)
    at $goroutine (/probes/rd_goroutinedouble/goroutines.js:138:21)
    at $runScheduled (/probes/rd_goroutinedouble/goroutines.js:184:13)
    at $schedule (/probes/rd_goroutinedouble/goroutines.js:208:9)
    at queueEntry (/probes/rd_goroutinedouble/goroutines.js:281:9)
    at $send (/probes/rd_goroutinedouble/goroutines.js:240:9)
    at fsCall·func1 (/probes/rd_goroutinedouble/main.go.3433946845:14028:11)
    at syscall/js.FuncOf.func1 (/syscall/js/gopherjs__js.go:78:5)
    at <anonymous> (/probes/rd_goroutinedouble/prelude.js:78:72)
    at FSReqCallback.wrapper [as oncomplete] (node:fs:870:5)

Node.js v24.22.1
exit 1
