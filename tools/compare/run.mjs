// Runs one reference converter over a formula list and prints one JSON object.
// Usage: node run.mjs katex|temml formulas.jsonl passes [emit]
// With "emit" the result also carries the converted output (used by the layout comparison).
// The converters are used as black boxes through their documented entry points.
import { readFileSync } from "node:fs";
import { performance } from "node:perf_hooks";

const [name, path, passesArg, emit] = process.argv.slice(2);
const passes = Number(passesArg || 1);
const formulas = readFileSync(path, "utf8").split("\n").filter(Boolean).map((line) => JSON.parse(line));

let convert, version;
if (name === "katex") {
  const katex = (await import("katex")).default;
  version = katex.version;
  convert = (f) => katex.renderToString(f.tex, { displayMode: f.display, output: "mathml", throwOnError: true, strict: "ignore" });
} else if (name === "temml") {
  const temml = (await import("temml")).default;
  version = temml.version;
  convert = (f) => temml.renderToString(f.tex, { displayMode: f.display, throwOnError: true });
} else {
  throw new Error("unknown converter " + name);
}

const results = [];
const times = [];
for (let pass = 0; pass < passes; pass++) {
  const start = performance.now();
  for (let i = 0; i < formulas.length; i++) {
    let out = null, error = "";
    try {
      out = convert(formulas[i]);
    } catch (e) {
      error = String(e && e.message ? e.message : e).split("\n")[0];
    }
    if (pass === 0) {
      if (out === null) {
        results.push({ ok: false, error });
      } else if (emit === "emit") {
        results.push({ ok: true, bytes: Buffer.byteLength(out, "utf8"), out });
      } else {
        results.push({ ok: true, bytes: Buffer.byteLength(out, "utf8") });
      }
    }
  }
  times.push(performance.now() - start);
}
process.stdout.write(JSON.stringify({ name, version, node: process.version, passMs: times, results }));
