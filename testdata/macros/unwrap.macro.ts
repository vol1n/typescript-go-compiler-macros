import type { CallFreestandingMacroExpression, Node } from "@typescript/ast";

/**
 * Unwraps the macro call, returning the first argument.
 * unwrap!(42) -> 42
 * unwrap!("hello") -> "hello"
 */
export function unwrap(node: CallFreestandingMacroExpression): Node {
    if (node.arguments?.nodes?.length > 0) {
        return node.arguments.nodes[0];
    }
    return node;
}
