# TypeScript Go Compiler with Macros
## (Experimental)
I added macros to TypeScript.
This is a derivative of `microsoft-typescript` that implements freestanding-macros.
It is not production ready, but it is cool.

## What this adds
- Macro import syntax: `import macro { hello } from "hello.macro.ts";`
- Freestanding macro syntax: `hello!("world");`
- Macro expansion phase to the compiler pipeline: 
    - runs after parsing and before binding directly on the AST
    - compiles `.macro.ts` files to JavaScript and loads them into the `goja` JS runtime
- A Go/JS TypeScript AST node codec
    - Uses `goja` proxies to avoid expensive AST serialization
    - Deserializes JavaScript (i.e. JSON AST) back into Go structs
- Emits valid JavaScript

## Example
```ts
// hello.macro.ts
import { SyntaxKind } from "@typescript/ast";

export function hello(node: any) {
  // get the first argument (should be a string literal)
  const firstArg = node.Arguments?.Nodes?.[0];

  if (!firstArg || firstArg.Kind !== SyntaxKind.StringLiteral) {
    return node; 
  }

  const originalText = firstArg.Text;
  const newText = "hello " + originalText;

  return {
    Kind: SyntaxKind.CallExpression,
    Expression: {
      Kind: SyntaxKind.PropertyAccessExpression,
      Expression: {
        Kind: SyntaxKind.Identifier,
        Text: "console",
      },
      Name: {
        Kind: SyntaxKind.Identifier,
        Text: "log",
      },
    },
    Arguments: {
      Nodes: [
        {
          Kind: SyntaxKind.StringLiteral,
          Text: newText,
        },
      ],
    },
  };
}
```

```ts
// index.ts
import macro { hello } from "./hello.macro";

hello!("world");
```

```sh
go build -o tsgo-with-macros ./typescript-go/cmd/tsgo 
./tsgo-with-macros index.ts --outDir ./dist
cat ./dist/index.js
> console.log("hello world");
node ./dist/index.js
> hello world
```

## Limitations
- Does not work with LSP (yet?)
- Not all AST nodes are implemented

## Acknowledgements
- [typescript-go](https://github.com/microsoft/typescript-go/tree/main)
- [goja](https://github.com/dop251/goja)
- [Swift](https://github.com/swiftlang/swift)
  - The macro API is heavily inspired by Swift's

This was just for fun, but if this is of interest to anyone maybe we can get this prod-ready. 
