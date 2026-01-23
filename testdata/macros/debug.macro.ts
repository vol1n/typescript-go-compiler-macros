import type { CallFreestandingMacroExpression, Node } from "@typescript/ast";

/**
 * Debug macro - logs the node structure and returns the first argument unchanged.
 * Useful for inspecting macro input during development.
 */
export function debug(node: CallFreestandingMacroExpression): Node {
    console.log("[debug macro] Received node kind:", node.kind);
    console.log("[debug macro] Arguments:", JSON.stringify(node.arguments, null, 2));
    
    // Return the first argument if available, otherwise return the whole node
    if (node.arguments?.nodes?.length > 0) {
        return node.arguments.nodes[0];
    }
    return node;
}
