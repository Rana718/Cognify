export function getWordAtCursor(editor: any): string {
  try {
    const block = editor?.getTextCursorPosition?.()?.block;
    const content = block?.content;
    if (!Array.isArray(content)) return "";

    return (
      content
        .map((node: any) => (typeof node?.text === "string" ? node.text : ""))
        .join("")
        .trim()
        .split(/\s+/)
        .pop() ?? ""
    );
  } catch {
    return "";
  }
}
