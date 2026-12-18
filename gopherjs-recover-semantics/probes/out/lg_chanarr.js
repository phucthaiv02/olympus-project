[compiler panic]  unexpected compiler panic while building package "main": requesting ID of instance main.E<T;> that hasn't been added to the set

Original stack trace:
   goroutine 1 [running]:
  runtime/debug.Stack()
  	/usr/local/go1.21/src/runtime/debug/stack.go:24 +0x5e
  github.com/gopherjs/gopherjs/compiler.bailout(...)
  	/app/compiler/utils.go:991
  github.com/gopherjs/gopherjs/compiler.Compile.func1()
  	/app/compiler/package.go:178 +0x1a7
  panic({0xbcb5a0?, 0xc00615d770?})
  	/usr/local/go1.21/src/runtime/panic.go:914 +0x21f
  github.com/gopherjs/gopherjs/compiler/internal/typeparams.(*InstanceSet).ID(0xc24120?, {{0xe45f50, 0xc0038ff720}, {0x0, 0x0, 0x0}, {0xc00615d6d0, 0x1, 0x1}})
  	/app/compiler/internal/typeparams/instance.go:187 +0xf3
  github.com/gopherjs/gopherjs/compiler/internal/typeparams.PackageInstanceSets.ID(0xc8a66a?, {{0xe45f50, 0xc0038ff720}, {0x0, 0x0, 0x0}, {0xc00615d6d0, 0x1, 0x1}})
  	/app/compiler/internal/typeparams/instance.go:284 +0x13d
  github.com/gopherjs/gopherjs/compiler.(*funcContext).instName(0xc0060da780, {{0xe45f50, 0xc0038ff720}, {0x0, 0x0, 0x0}, {0xc00615d6d0, 0x1, 0x1}})
  	/app/compiler/utils.go:476 +0x21d
  github.com/gopherjs/gopherjs/compiler.(*funcContext).typeName(0xc0060da780, {0xe3ddd8?, 0xc00027c540?})
  	/app/compiler/utils.go:548 +0x745
  github.com/gopherjs/gopherjs/compiler.(*funcContext).initArgs(0xc8e8ef?, {0xe3dec8?, 0xc002b81830})
  	/app/compiler/package.go:302 +0x5e
  github.com/gopherjs/gopherjs/compiler.(*funcContext).anonTypeDecls.func1()
  	/app/compiler/decls.go:634 +0xac
  github.com/gopherjs/gopherjs/compiler/internal/dce.(*Collector).CollectDCEDeps(0xc00039b528, {0xe3be40?, 0xc006153680?}, 0xc00121ebb8)
  	/app/compiler/internal/dce/collector.go:33 +0x9c
  github.com/gopherjs/gopherjs/compiler.(*funcContext).anonTypeDecls(0xc0060da780, {0xc00615cac0, 0x2, 0x1?})
  	/app/compiler/decls.go:633 +0x285
  github.com/gopherjs/gopherjs/compiler.Compile(0xc000fa21b0, 0xc0012707e0, 0x0)
  	/app/compiler/package.go:207 +0x5e8
  github.com/gopherjs/gopherjs/build.(*Session).compilePackage(0xc0001db720, 0xc000fa21b0, 0xc0001d6930?)
  	/app/build/build.go:1300 +0x65
  github.com/gopherjs/gopherjs/build.(*Session).prepareAndCompilePackages(0xc0001db720, 0xc000fa21b0)
  	/app/build/build.go:1282 +0x13b
  github.com/gopherjs/gopherjs/build.(*Session).BuildProject(0x7ffc304c8dea?, 0xc0002256e8?)
  	/app/build/build.go:1047 +0x105
  github.com/gopherjs/gopherjs/build.(*Session).BuildFiles(0xc0001db720, {0xc000199700, 0x1, 0x1}, {0xc0001ae480, 0x25}, {0xc0001d41b0?, 0x0?})
  	/app/build/build.go:1018 +0xbf6
  main.main.func4(0xc0001a4c00?, {0xc000199700, 0x1, 0x1})
  	/app/tool.go:301 +0x347
  github.com/spf13/cobra.(*Command).execute(0xc000229080, {0xc0001996c0, 0x1, 0x1})
  	/opt/go/pkg/mod/github.com/spf13/cobra@v1.9.1/command.go:1015 +0xa9c
  github.com/spf13/cobra.(*Command).ExecuteC(0xc000234000)
  	/opt/go/pkg/mod/github.com/spf13/cobra@v1.9.1/command.go:1148 +0x40c
  github.com/spf13/cobra.(*Command).Execute(...)
  	/opt/go/pkg/mod/github.com/spf13/cobra@v1.9.1/command.go:1071
  main.main()
  	/app/tool.go:589 +0x171b
  

exit 1
