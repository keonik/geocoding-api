import { afterAll, expect, test } from "bun:test";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { governing, loadAdrs, problems } from "./adrs";

const root = mkdtempSync(join(tmpdir(), "adrs-"));
afterAll(() => rmSync(root, { recursive: true }));

const write = (path: string, text: string) => {
  mkdirSync(join(root, path, ".."), { recursive: true });
  writeFileSync(join(root, path), text);
};
const adr = (front: string) => `---\n${front}\n---\n\n# Title\n`;

write("server/src/lib/dnc/gate.ts", "");
write("server/src/lib/sms.ts", "");
write(
  "docs/adr/0001-dnc.md",
  adr('status: accepted\nsummary: DNC gate.\ngoverns:\n  - "server/src/lib/dnc/**"'),
);
write(
  "docs/adr/0002-sms.md",
  adr('status: accepted\nsummary: SMS.\ngoverns:\n  - "server/src/lib/sms.ts"'),
);
write("docs/adr/0003-old.md", adr("status: superseded by 0001\ngoverns: []"));
write("docs/adr/README.md", "not an ADR");

test("a path lists only the accepted ADRs that govern it, a folder those governing anything inside", () => {
  const adrs = loadAdrs(root);
  const files = (paths: string[]) => governing(root, adrs, paths).map((a) => a.file);
  expect(files(["server/src/lib/sms.ts"])).toEqual(["docs/adr/0002-sms.md"]);
  expect(files(["server/src/lib/"])).toEqual(["docs/adr/0001-dnc.md", "docs/adr/0002-sms.md"]);
  expect(files(["client/src/main.tsx"])).toEqual([]);
});

test("the check passes a sound set and names a glob that matches nothing or a missing field", () => {
  expect(problems(root, loadAdrs(root))).toEqual([]);
  write("docs/adr/0004-moved.md", adr('status: accepted\ngoverns:\n  - "server/src/gone.ts"'));
  write("docs/adr/0005-vague.md", adr("status: proposed"));
  write("docs/adr/0006-broken.md", adr("status: [accepted"));
  write("docs/adr/0007-stray.md", adr("status: superseded by 0099"));
  write(
    "docs/adr/0008-scalar.md",
    adr("status: accepted\nsummary: S.\ngoverns: server/src/lib/sms.ts"),
  );
  write(
    "docs/adr/NNNN-crlf.md",
    adr('status: accepted\nsummary: S.\ngoverns:\n  - "server/src/lib/sms.ts"').replaceAll(
      "\n",
      "\r\n",
    ),
  );
  expect(problems(root, loadAdrs(root))).toEqual([
    "docs/adr/0004-moved.md: no summary",
    'docs/adr/0004-moved.md: governs "server/src/gone.ts" matches no file',
    'docs/adr/0005-vague.md: status must be accepted, retired or "superseded by NNNN"',
    expect.stringMatching(/^docs\/adr\/0006-broken\.md: invalid frontmatter: /),
    "docs/adr/0007-stray.md: superseded by 0099, which does not exist",
    "docs/adr/0008-scalar.md: invalid frontmatter: governs must be a list of strings",
  ]);
});
