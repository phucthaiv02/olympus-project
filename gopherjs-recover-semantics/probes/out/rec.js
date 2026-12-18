helper got <nil>
direct got p1
deferRecoverDirect <nil>
mv recovered: p3
promoted recovered: p4
iface recovered: <nil>
/probes/rec/main.go.938221403:1855
        throw err;
        ^

Error: p5
    at $callDeferred (/probes/rec/goroutines.js:59:27)
    at Object.main.viaIface (/probes/rec/main.go:52:2)
    at Object.main.main (/probes/rec/main.go:127:3)
    at Object.$init (/probes/rec/main.go:122:7)
    at fun (/probes/rec/goroutines.js:140:40)
    at $goroutine (/probes/rec/goroutines.js:138:21)
    at $runScheduled (/probes/rec/goroutines.js:184:13)
    at $schedule (/probes/rec/goroutines.js:208:9)
    at queueEntry (/probes/rec/goroutines.js:281:9)
    at $send (/probes/rec/goroutines.js:240:9)
    at fsCall·func1 (/probes/rec/main.go.938221403:14033:11)
    at syscall/js.FuncOf.func1 (/syscall/js/gopherjs__js.go:78:5)
    at <anonymous> (/probes/rec/prelude.js:78:72)
    at FSReqCallback.wrapper [as oncomplete] (node:fs:870:5)

Node.js v24.22.1
exit 1
