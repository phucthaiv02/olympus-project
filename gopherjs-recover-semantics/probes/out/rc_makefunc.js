makefunc recovered: <nil>
x => escaped to caller: r3
/probes/rc_makefunc/main.go.2902168080:1855
        throw err;
        ^

Error: JavaScript error: Cannot read properties of undefined (reading '0')
    at $callDeferred (/probes/rc_makefunc/goroutines.js:59:27)
    at $panic (/probes/rc_makefunc/goroutines.js:118:5)
    at syscall/js.Value.New.func1 (/syscall/js/gopherjs__js.go:259:4)
    at $callDeferred (/probes/rc_makefunc/goroutines.js:71:29)
    at $panic (/probes/rc_makefunc/goroutines.js:118:5)
    at syscall/js.convertJSError (/syscall/js/gopherjs__js.go:182:4)
    at $callDeferred (/probes/rc_makefunc/goroutines.js:71:29)
    at $panic (/probes/rc_makefunc/goroutines.js:118:5)
    at $callDeferred (/probes/rc_makefunc/goroutines.js:18:13)
    at Object.fsCall$1 [as $blk] (/probes/rc_makefunc/main.go.2902168080:14116:141)
    at Object.syscall.Write (/syscall/fs_js.go:435:3)
    at Object.internal/poll.ignoringEINTRIO (/internal/poll/fd_unix.go:736:4)
    at Object.internal/poll.FD.Write (/internal/poll/fd_unix.go:380:4)
    at Object.os.File.write (/os/file_posix.go:46:3)
    at Object.os.File.Write (/os/file.go:183:3)
    at Object.fmt.Fprintln (/fmt/print.go:305:3)
    at Object.Println$1 [as $blk] (/probes/rc_makefunc/main.go.2902168080:23273:84)
    at Object.main.try.func1 (/probes/rc_makefunc/main.go:31:5)
    at $callDeferred (/probes/rc_makefunc/goroutines.js:71:29)
    at Object.main.try (/probes/rc_makefunc/main.go:36:2)
    at Object.main$1 [as $blk] (/probes/rc_makefunc/main.go.2902168080:24795:61)
    at Object.$init (/probes/rc_makefunc/main.go:38:7)
    at fun (/probes/rc_makefunc/goroutines.js:140:40)
    at $goroutine (/probes/rc_makefunc/goroutines.js:138:21)
    at $runScheduled (/probes/rc_makefunc/goroutines.js:184:13)
    at $schedule (/probes/rc_makefunc/goroutines.js:208:9)
    at queueEntry (/probes/rc_makefunc/goroutines.js:281:9)
    at $send (/probes/rc_makefunc/goroutines.js:240:9)
    at fsCall·func1 (/probes/rc_makefunc/main.go.2902168080:14104:11)
    at syscall/js.FuncOf.func1 (/syscall/js/gopherjs__js.go:78:5)
    at <anonymous> (/probes/rc_makefunc/prelude.js:78:72)
    at FSReqCallback.wrapper [as oncomplete] (node:fs:870:5)

Node.js v24.22.1
exit 1
