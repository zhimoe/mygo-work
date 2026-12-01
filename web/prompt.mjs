// Pure helpers for the composer. Kept free of DOM access so node:test can
// cover the matching rules without a webview.

export function mentionContext(value, caret) {
  const before = value.slice(0, caret);
  const match = /(^|\s)@([^\s@]{0,64})$/.exec(before);
  if (!match) return null;
  const query = match[2];
  return { start: before.length - query.length - 1, query };
}

export function slashContext(value, caret) {
  const before = value.slice(0, caret);
  const match = /^\/([^\s/]{0,32})$/.exec(before);
  if (!match) return null;
  return { start: 0, query: match[1] };
}

export function fuzzyScore(query, text) {
  query = query.toLowerCase();
  text = text.toLowerCase();
  if (!query) return 0;
  let score = 0;
  let streak = 0;
  let index = 0;
  for (let i = 0; i < text.length && index < query.length; i++) {
    if (text[i] !== query[index]) {
      streak = 0;
      continue;
    }
    index++;
    streak++;
    score += 1 + streak;
    const previous = text[i - 1];
    if (i === 0 || previous === "/" || previous === "_" || previous === "-" || previous === ".") score += 4;
  }
  return index === query.length ? score : null;
}

export function filterFiles(query, files, limit = 8) {
  const lower = query.toLowerCase();
  const matched = [];
  for (const file of files) {
    let score = fuzzyScore(query, file);
    if (score === null) continue;
    const base = file.slice(file.lastIndexOf("/") + 1).toLowerCase();
    if (lower && base.startsWith(lower)) score += 20;
    score -= file.length * 0.5;
    matched.push({ file, score });
  }
  matched.sort((a, b) => b.score - a.score || a.file.length - b.file.length || a.file.localeCompare(b.file));
  return matched.slice(0, limit).map((item) => item.file);
}

export function filterCommands(query, commands, limit = 8) {
  const matched = [];
  for (const command of commands) {
    const score = fuzzyScore(query, command.id + " " + command.label);
    if (score !== null) matched.push({ command, score });
  }
  matched.sort((a, b) => b.score - a.score);
  return matched.slice(0, limit).map((item) => item.command);
}

export function replaceToken(value, start, end, insert) {
  let addition = insert;
  const before = value.slice(0, start);
  const after = value.slice(end);
  if (/^\s/.test(after) && /\s$/.test(addition)) addition = addition.replace(/\s+$/, "");
  return { value: before + addition + after, caret: (before + addition).length };
}
