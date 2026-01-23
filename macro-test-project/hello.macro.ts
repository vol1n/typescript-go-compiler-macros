import { SyntaxKind } from "@typescript/ast";

export function hello(node: any) {
  // node is a CallFreestandingMacroExpression
  // We want to transform hello!("world") into console.log("hello world")

  // Get the first argument (should be a string literal)
  const firstArg = node.Arguments?.Nodes?.[0];

  console.log("[javascript] firstArg: ", JSON.stringify(firstArg, null, 2));
  if (!firstArg || firstArg.Kind !== SyntaxKind.StringLiteral) {
    console.log("[javascript] kind: ", firstArg.kind);
    return node; // fallback: return unchanged
  }

  // Get the string value and prepend "hello "
  const originalText = firstArg.Text;
  const newText = "hello " + originalText;

  // Create a new CallExpression: console.log("hello world")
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
