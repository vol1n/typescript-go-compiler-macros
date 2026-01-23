import { SyntaxKind } from "@typescript/ast";
import type { CallFreestandingMacroExpression, Identifier, Node } from "@typescript/ast";

/**
 * Converts an identifier to its string representation.
 * stringify!(foo) -> "foo"
 */
export function stringify(node: CallFreestandingMacroExpression): Node {
    if (node.arguments?.nodes?.length > 0) {
        const firstArg = node.arguments.nodes[0];
        if (firstArg.kind === SyntaxKind.Identifier) {
            // Create a StringLiteral node with the identifier's text
            return {
                kind: SyntaxKind.StringLiteral,
                text: (firstArg as Identifier).text,
            } as Node;
        }
    }
    return node;
}
