[compiler panic]  unexpected basic type: int in nil

Occurred while compiling statement at /probes/lg_alias/main.go:3:49:
  return []any{A{}, B{}}

Detailed AST:
     0  *ast.ReturnStmt {
     1  .  Return: /probes/lg_alias/main.go:3:49
     2  .  Results: []ast.Expr (len = 1) {
     3  .  .  0: *ast.CompositeLit {
     4  .  .  .  Type: *ast.ArrayType {
     5  .  .  .  .  Lbrack: /probes/lg_alias/main.go:3:56
     6  .  .  .  .  Elt: *ast.Ident {
     7  .  .  .  .  .  NamePos: /probes/lg_alias/main.go:3:58
     8  .  .  .  .  .  Name: "any"
     9  .  .  .  .  }
    10  .  .  .  }
    11  .  .  .  Lbrace: /probes/lg_alias/main.go:3:61
    12  .  .  .  Elts: []ast.Expr (len = 2) {
    13  .  .  .  .  0: *ast.CompositeLit {
    14  .  .  .  .  .  Type: *ast.Ident {
    15  .  .  .  .  .  .  NamePos: /probes/lg_alias/main.go:3:62
    16  .  .  .  .  .  .  Name: "A"
    17  .  .  .  .  .  .  Obj: *ast.Object {
    18  .  .  .  .  .  .  .  Kind: type
    19  .  .  .  .  .  .  .  Name: "A"
    20  .  .  .  .  .  .  .  Decl: *ast.TypeSpec {
    21  .  .  .  .  .  .  .  .  Name: *ast.Ident {
    22  .  .  .  .  .  .  .  .  .  NamePos: /probes/lg_alias/main.go:3:28
    23  .  .  .  .  .  .  .  .  .  Name: "A"
    24  .  .  .  .  .  .  .  .  .  Obj: *(obj @ 17)
    25  .  .  .  .  .  .  .  .  }
    26  .  .  .  .  .  .  .  .  Assign: /probes/lg_alias/main.go:3:30
    27  .  .  .  .  .  .  .  .  Type: *ast.ArrayType {
    28  .  .  .  .  .  .  .  .  .  Lbrack: /probes/lg_alias/main.go:3:32
    29  .  .  .  .  .  .  .  .  .  Elt: *ast.Ident {
    30  .  .  .  .  .  .  .  .  .  .  NamePos: /probes/lg_alias/main.go:3:34
    31  .  .  .  .  .  .  .  .  .  .  Name: "T"
    32  .  .  .  .  .  .  .  .  .  .  Obj: *ast.Object {
    33  .  .  .  .  .  .  .  .  .  .  .  Kind: type
    34  .  .  .  .  .  .  .  .  .  .  .  Name: "T"
    35  .  .  .  .  .  .  .  .  .  .  .  Decl: *ast.Field {
    36  .  .  .  .  .  .  .  .  .  .  .  .  Names: []*ast.Ident (len = 1) {
    37  .  .  .  .  .  .  .  .  .  .  .  .  .  0: *ast.Ident {
    38  .  .  .  .  .  .  .  .  .  .  .  .  .  .  NamePos: /probes/lg_alias/main.go:3:8
    39  .  .  .  .  .  .  .  .  .  .  .  .  .  .  Name: "T"
    40  .  .  .  .  .  .  .  .  .  .  .  .  .  .  Obj: *(obj @ 32)
    41  .  .  .  .  .  .  .  .  .  .  .  .  .  }
    42  .  .  .  .  .  .  .  .  .  .  .  .  }
    43  .  .  .  .  .  .  .  .  .  .  .  .  Type: *ast.Ident {
    44  .  .  .  .  .  .  .  .  .  .  .  .  .  NamePos: /probes/lg_alias/main.go:3:10
    45  .  .  .  .  .  .  .  .  .  .  .  .  .  Name: "any"
    46  .  .  .  .  .  .  .  .  .  .  .  .  }
    47  .  .  .  .  .  .  .  .  .  .  .  }
    48  .  .  .  .  .  .  .  .  .  .  }
    49  .  .  .  .  .  .  .  .  .  }
    50  .  .  .  .  .  .  .  .  }
    51  .  .  .  .  .  .  .  }
    52  .  .  .  .  .  .  }
    53  .  .  .  .  .  }
    54  .  .  .  .  .  Lbrace: /probes/lg_alias/main.go:3:63
    55  .  .  .  .  .  Elts: []ast.Expr (len = 0) {}
    56  .  .  .  .  .  Rbrace: /probes/lg_alias/main.go:3:64
    57  .  .  .  .  .  Incomplete: false
    58  .  .  .  .  }
    59  .  .  .  .  1: *ast.CompositeLit {
    60  .  .  .  .  .  Type: *ast.Ident {
    61  .  .  .  .  .  .  NamePos: /probes/lg_alias/main.go:3:67
    62  .  .  .  .  .  .  Name: "B"
    63  .  .  .  .  .  .  Obj: *ast.Object {
    64  .  .  .  .  .  .  .  Kind: type
    65  .  .  .  .  .  .  .  Name: "B"
    66  .  .  .  .  .  .  .  Decl: *ast.TypeSpec {
    67  .  .  .  .  .  .  .  .  Name: *ast.Ident {
    68  .  .  .  .  .  .  .  .  .  NamePos: /probes/lg_alias/main.go:3:42
    69  .  .  .  .  .  .  .  .  .  Name: "B"
    70  .  .  .  .  .  .  .  .  .  Obj: *(obj @ 63)
    71  .  .  .  .  .  .  .  .  }
    72  .  .  .  .  .  .  .  .  Assign: -
    73  .  .  .  .  .  .  .  .  Type: *ast.ArrayType {
    74  .  .  .  .  .  .  .  .  .  Lbrack: /probes/lg_alias/main.go:3:44
    75  .  .  .  .  .  .  .  .  .  Elt: *ast.Ident {
    76  .  .  .  .  .  .  .  .  .  .  NamePos: /probes/lg_alias/main.go:3:46
    77  .  .  .  .  .  .  .  .  .  .  Name: "T"
    78  .  .  .  .  .  .  .  .  .  .  Obj: *(obj @ 32)
    79  .  .  .  .  .  .  .  .  .  }
    80  .  .  .  .  .  .  .  .  }
    81  .  .  .  .  .  .  .  }
    82  .  .  .  .  .  .  }
    83  .  .  .  .  .  }
    84  .  .  .  .  .  Lbrace: /probes/lg_alias/main.go:3:68
    85  .  .  .  .  .  Elts: []ast.Expr (len = 0) {}
    86  .  .  .  .  .  Rbrace: /probes/lg_alias/main.go:3:69
    87  .  .  .  .  .  Incomplete: false
    88  .  .  .  .  }
    89  .  .  .  }
    90  .  .  .  Rbrace: /probes/lg_alias/main.go:3:70
    91  .  .  .  Incomplete: false
    92  .  .  }
    93  .  }
    94  }
building package "main"

Original stack trace:
   goroutine 1 [running]:
  runtime/debug.Stack()
  	/usr/local/go1.21/src/runtime/debug/stack.go:24 +0x5e
  github.com/gopherjs/gopherjs/compiler.bailout(...)
  	/app/compiler/utils.go:991
  github.com/gopherjs/gopherjs/compiler.(*funcContext).translateStmt.func1()
  	/app/compiler/statements.go:37 +0x78
  panic({0xbcb5a0?, 0xc00617b3d0?})
  	/usr/local/go1.21/src/runtime/panic.go:914 +0x21f
  github.com/gopherjs/gopherjs/compiler.(*funcContext).translateExpr(0xc00606fcc0, {0xe3fc90, 0xc00612df80})
  	/app/compiler/expressions.go:847 +0x9f4e
  github.com/gopherjs/gopherjs/compiler.(*funcContext).translateExpr.func1({0xe3de78, 0xc0021e29f0})
  	/app/compiler/expressions.go:134 +0x65
  github.com/gopherjs/gopherjs/compiler.(*funcContext).translateExpr(0xc00606fcc0, {0xe40260, 0xc0015d04c0})
  	/app/compiler/expressions.go:165 +0x5ac
  github.com/gopherjs/gopherjs/compiler.(*funcContext).translateImplicitConversion(0x454a0f?, {0xe40260?, 0xc0015d04c0}, {0xe3de28, 0xc000180b90})
  	/app/compiler/expressions.go:1423 +0x68d
  github.com/gopherjs/gopherjs/compiler.(*funcContext).translateImplicitConversionWithCloning(0xc00617b280?, {0xe40260?, 0xc0015d04c0}, {0xe3de28, 0xc000180b90})
  	/app/compiler/expressions.go:1370 +0x125
  github.com/gopherjs/gopherjs/compiler.(*funcContext).translateExpr.func1({0xe3de28, 0xc000180b90})
  	/app/compiler/expressions.go:147 +0x225
  github.com/gopherjs/gopherjs/compiler.(*funcContext).translateExpr(0xc00606fcc0, {0xe40260, 0xc0015d0500})
  	/app/compiler/expressions.go:165 +0x5ac
  github.com/gopherjs/gopherjs/compiler.(*funcContext).translateImplicitConversion(0xc00606fcc0?, {0xe40260?, 0xc0015d0500}, {0xe3de28, 0xc000180b90})
  	/app/compiler/expressions.go:1423 +0x68d
  github.com/gopherjs/gopherjs/compiler.(*funcContext).translateResults(0xc00606fcc0, {0xc000f561f0, 0x1, 0xc0043434b0?})
  	/app/compiler/statements.go:786 +0x331
  github.com/gopherjs/gopherjs/compiler.(*funcContext).translateStmt(0xc00606fcc0, {0xe3ff60, 0xc0011d5800}, 0x0)
  	/app/compiler/statements.go:339 +0x2625
  github.com/gopherjs/gopherjs/compiler.(*funcContext).translateStmtList(...)
  	/app/compiler/statements.go:20
  github.com/gopherjs/gopherjs/compiler.(*funcContext).translateFunctionBody.func1()
  	/app/compiler/functions.go:265 +0x32d
  github.com/gopherjs/gopherjs/compiler.(*funcContext).CatchOutput(0xc00606fcc0, 0x2, 0x6000?)
  	/app/compiler/utils.go:103 +0x7e
  github.com/gopherjs/gopherjs/compiler.(*funcContext).translateFunctionBody(0xc00606fcc0, 0xc000fd30c0, 0x0, 0xc0012fc600)
  	/app/compiler/functions.go:239 +0x23f
  github.com/gopherjs/gopherjs/compiler.(*funcContext).translateStandaloneFunction(0xc00606fcc0, 0xc0012fc630)
  	/app/compiler/functions.go:126 +0x105
  github.com/gopherjs/gopherjs/compiler.(*funcContext).translateTopLevelFunction(0xc00606fb80?, 0xe461d0?)
  	/app/compiler/functions.go:103 +0x26
  github.com/gopherjs/gopherjs/compiler.(*funcContext).newFuncDecl.func2()
  	/app/compiler/decls.go:385 +0x57
  github.com/gopherjs/gopherjs/compiler/internal/dce.(*Collector).CollectDCEDeps(0xc0009a6f78, {0xe3be40?, 0xc006184780?}, 0xc001b3e970)
  	/app/compiler/internal/dce/collector.go:33 +0x9c
  github.com/gopherjs/gopherjs/compiler.(*funcContext).newFuncDecl(0xc00606fb80, 0xc0012fc630, {{0xe461d0, 0xc0020ae0c0}, {0xc0043434b0, 0x1, 0x1}, {0x0, 0x0, 0x0}})
  	/app/compiler/decls.go:384 +0x5a5
  github.com/gopherjs/gopherjs/compiler.(*funcContext).funcDecls(0xc00606fb80, {0xc00617b0e0, 0x2, 0x0?})
  	/app/compiler/decls.go:336 +0x774
  github.com/gopherjs/gopherjs/compiler.Compile(0xc00103bdd0, 0xc000fd3440, 0x0)
  	/app/compiler/package.go:191 +0x550
  github.com/gopherjs/gopherjs/build.(*Session).compilePackage(0xc000181770, 0xc00103bdd0, 0xc0001d8930?)
  	/app/build/build.go:1300 +0x65
  github.com/gopherjs/gopherjs/build.(*Session).prepareAndCompilePackages(0xc000181770, 0xc00103bdd0)
  	/app/build/build.go:1282 +0x13b
  github.com/gopherjs/gopherjs/build.(*Session).BuildProject(0x7fffa61a3dec?, 0xc0002256e8?)
  	/app/build/build.go:1047 +0x105
  github.com/gopherjs/gopherjs/build.(*Session).BuildFiles(0xc000181770, {0xc00019b700, 0x1, 0x1}, {0xc0001b0480, 0x23}, {0xc0001c3900?, 0x0?})
  	/app/build/build.go:1018 +0xbf6
  main.main.func4(0xc0001a6c00?, {0xc00019b700, 0x1, 0x1})
  	/app/tool.go:301 +0x347
  github.com/spf13/cobra.(*Command).execute(0xc000229080, {0xc00019b6c0, 0x1, 0x1})
  	/opt/go/pkg/mod/github.com/spf13/cobra@v1.9.1/command.go:1015 +0xa9c
  github.com/spf13/cobra.(*Command).ExecuteC(0xc000236000)
  	/opt/go/pkg/mod/github.com/spf13/cobra@v1.9.1/command.go:1148 +0x40c
  github.com/spf13/cobra.(*Command).Execute(...)
  	/opt/go/pkg/mod/github.com/spf13/cobra@v1.9.1/command.go:1071
  main.main()
  	/app/tool.go:589 +0x171b
  

exit 1
