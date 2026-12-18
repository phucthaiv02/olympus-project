[compiler panic]  unexpected compiler panic while building package "main": requesting ID of instance main.Node<T;> that hasn't been added to the set

Original stack trace:
   goroutine 1 [running]:
  runtime/debug.Stack()
  	/usr/local/go1.21/src/runtime/debug/stack.go:24 +0x5e
  github.com/gopherjs/gopherjs/compiler.bailout(...)
  	/app/compiler/utils.go:991
  github.com/gopherjs/gopherjs/compiler.Compile.func1()
  	/app/compiler/package.go:178 +0x1a7
  panic({0xbcb5a0?, 0xc005fb65f0?})
  	/usr/local/go1.21/src/runtime/panic.go:914 +0x21f
  github.com/gopherjs/gopherjs/compiler/internal/typeparams.(*InstanceSet).ID(0xc24120?, {{0xe45f50, 0xc003b83b80}, {0x0, 0x0, 0x0}, {0xc005fb65a0, 0x1, 0x1}})
  	/app/compiler/internal/typeparams/instance.go:187 +0xf3
  github.com/gopherjs/gopherjs/compiler/internal/typeparams.PackageInstanceSets.ID(0xc8a66a?, {{0xe45f50, 0xc003b83b80}, {0x0, 0x0, 0x0}, {0xc005fb65a0, 0x1, 0x1}})
  	/app/compiler/internal/typeparams/instance.go:284 +0x13d
  github.com/gopherjs/gopherjs/compiler.(*funcContext).instName(0xc005dd1e00, {{0xe45f50, 0xc003b83b80}, {0x0, 0x0, 0x0}, {0xc005fb65a0, 0x1, 0x1}})
  	/app/compiler/utils.go:476 +0x21d
  github.com/gopherjs/gopherjs/compiler.(*funcContext).typeName(0xc005dd1e00, {0xe3ddd8?, 0xc0027b6930?})
  	/app/compiler/utils.go:548 +0x745
  github.com/gopherjs/gopherjs/compiler.(*funcContext).initArgs(0xc005dd1e00, {0xe3df40?, 0xc0012ff6c0})
  	/app/compiler/package.go:319 +0x331
  github.com/gopherjs/gopherjs/compiler.(*funcContext).anonTypeDecls.func1()
  	/app/compiler/decls.go:634 +0xac
  github.com/gopherjs/gopherjs/compiler/internal/dce.(*Collector).CollectDCEDeps(0xc000219798, {0xe3be40?, 0xc005f9de00?}, 0xc001a1ebb8)
  	/app/compiler/internal/dce/collector.go:33 +0x9c
  github.com/gopherjs/gopherjs/compiler.(*funcContext).anonTypeDecls(0xc005dd1e00, {0xc005ef7c70, 0x2, 0xc?})
  	/app/compiler/decls.go:633 +0x285
  github.com/gopherjs/gopherjs/compiler.Compile(0xc00104cfc0, 0xc001540760, 0x0)
  	/app/compiler/package.go:207 +0x5e8
  github.com/gopherjs/gopherjs/build.(*Session).compilePackage(0xc00009f770, 0xc00104cfc0, 0xc000047c60?)
  	/app/build/build.go:1300 +0x65
  github.com/gopherjs/gopherjs/build.(*Session).prepareAndCompilePackages(0xc00009f770, 0xc00104cfc0)
  	/app/build/build.go:1282 +0x13b
  github.com/gopherjs/gopherjs/build.(*Session).BuildProject(0x7ffd2f769ded?, 0xc0001a36e8?)
  	/app/build/build.go:1047 +0x105
  github.com/gopherjs/gopherjs/build.(*Session).BuildFiles(0xc00009f770, {0xc000045740, 0x1, 0x1}, {0xc0000404b0, 0x22}, {0xc000015980?, 0x0?})
  	/app/build/build.go:1018 +0xbf6
  main.main.func4(0xc000038d00?, {0xc000045740, 0x1, 0x1})
  	/app/tool.go:301 +0x347
  github.com/spf13/cobra.(*Command).execute(0xc0001a5080, {0xc000045700, 0x1, 0x1})
  	/opt/go/pkg/mod/github.com/spf13/cobra@v1.9.1/command.go:1015 +0xa9c
  github.com/spf13/cobra.(*Command).ExecuteC(0xc0001ae000)
  	/opt/go/pkg/mod/github.com/spf13/cobra@v1.9.1/command.go:1148 +0x40c
  github.com/spf13/cobra.(*Command).Execute(...)
  	/opt/go/pkg/mod/github.com/spf13/cobra@v1.9.1/command.go:1071
  main.main()
  	/app/tool.go:589 +0x171b
  

exit 1
