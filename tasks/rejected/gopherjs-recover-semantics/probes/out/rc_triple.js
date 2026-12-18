triple third
x => escaped to caller: second
/probes/rc_triple/main.go.1806941581:1855
        throw err;
        ^

Error: first
    at $callDeferred (/probes/rc_triple/goroutines.js:59:27)
    at Object.main.try (/probes/rc_triple/main.go:36:2)
    at Object.main$1 [as $blk] (/probes/rc_triple/main.go.1806941581:24719:61)
    at Object.$init (/probes/rc_triple/main.go:38:7)
    at fun (/probes/rc_triple/goroutines.js:140:40)
    at $goroutine (/probes/rc_triple/goroutines.js:138:21)
    at $runScheduled (/probes/rc_triple/goroutines.js:184:13)
    at $schedule (/probes/rc_triple/goroutines.js:208:9)
    at queueEntry (/probes/rc_triple/goroutines.js:281:9)
    at $send (/probes/rc_triple/goroutines.js:240:9)
    at fsCall·func1 (/probes/rc_triple/main.go.1806941581:14028:11)
    at syscall/js.FuncOf.func1 (/syscall/js/gopherjs__js.go:78:5)
    at <anonymous> (/probes/rc_triple/prelude.js:78:72)
    at FSReqCallback.wrapper [as oncomplete] (node:fs:870:5)

Node.js v24.22.1
exit 1
