import test from "node:test";
import assert from "node:assert/strict";
import { filterCommands, filterFiles, fuzzyScore, mentionContext, replaceToken, slashContext } from "../web/prompt.mjs";

test("mention context finds the token before the caret", () => {
  assert.deepEqual(mentionContext("fix @sam", 8), { start: 4, query: "sam" });
  assert.deepEqual(mentionContext("@sam", 4), { start: 0, query: "sam" });
  assert.deepEqual(mentionContext("line\n@src/app", 13), { start: 5, query: "src/app" });
  assert.equal(mentionContext("mail@sam", 8), null);
  assert.equal(mentionContext("fix @sam done", 13), null);
});

test("slash context only matches a command at the start", () => {
  assert.deepEqual(slashContext("/new", 4), { start: 0, query: "new" });
  assert.deepEqual(slashContext("/", 1), { start: 0, query: "" });
  assert.equal(slashContext("/new task", 9), null);
  assert.equal(slashContext(" /new", 5), null);
});

test("fuzzy score matches subsequences", () => {
  assert.notEqual(fuzzyScore("sam", "src/app/sample.csv"), null);
  assert.notEqual(fuzzyScore("readme", "README.md"), null);
  assert.equal(fuzzyScore("xyz", "README.md"), null);
  assert.equal(fuzzyScore("", "anything"), 0);
});

test("filterFiles prefers shorter, stronger matches", () => {
  const files = ["src/components/sample.ts", "sample.csv", "README.md", "src/app/sample.ts"];
  const result = filterFiles("sam", files, 3);
  assert.equal(result[0], "sample.csv");
  assert.ok(result.includes("src/app/sample.ts"));
  assert.ok(!result.includes("README.md"));
});

test("filterCommands matches ids and labels", () => {
  const commands = [
    { id: "new", label: "New task" },
    { id: "settings", label: "Settings" },
  ];
  assert.deepEqual(filterCommands("set", commands).map((item) => item.id), ["settings"]);
  assert.deepEqual(filterCommands("", commands).map((item) => item.id), ["new", "settings"]);
});

test("replaceToken keeps the caret after the insertion", () => {
  const result = replaceToken("fix @sam please", 4, 8, "@sample.csv ");
  assert.equal(result.value, "fix @sample.csv please");
  assert.equal(result.caret, "fix @sample.csv".length);
});
