/**
 * Directory and share images: `bun run store` builds the binary, boots it on a
 * fresh temp SQLite database fed through the Maildir intake with fictional
 * reports (example.com, example.org, documentation IP ranges), and writes
 * 1280x800 screenshots, the 512px logo and the 1200x630 share image to store/
 * (git-ignored).
 */
import { type ChildProcess, spawn } from "node:child_process";
import {
  copyFile,
  mkdir,
  mkdtemp,
  readFile,
  rm,
  writeFile,
} from "node:fs/promises";
import { tmpdir } from "node:os";
import path from "node:path";
import { expect, test, type Page } from "@playwright/test";

const ROOT = path.join(import.meta.dirname, "..");
const OUT = path.resolve(process.env.STORE_DIR ?? path.join(ROOT, "store"));
const PORT = Number(process.env.STORE_PORT ?? 19200);
const BASE = `http://127.0.0.1:${PORT}`;

test.skip(process.env.STORE !== "1", "STORE=1 only");
test.use({
  viewport: { width: 1280, height: 800 },
  colorScheme: "light",
  baseURL: BASE,
});

// Fictional senders. Each is a documentation address (RFC 5737).
// spfDomain and dkimDomain default to the header_from domain; a sender that signs
// or bounces as another domain does not align with it. No dkimDomain on a failing
// sender means the mail carried no signature at all.
type Sender = {
  ip: string;
  spf: boolean;
  dkim: boolean;
  weight: number;
  selector?: string;
  spfDomain?: string;
  dkimDomain?: string;
};
const SENDERS: Sender[] = [
  { ip: "192.0.2.10", spf: true, dkim: true, weight: 40, selector: "google" }, // the main mail platform
  { ip: "192.0.2.25", spf: true, dkim: true, weight: 18, selector: "s1" }, // the office relay
  {
    ip: "198.51.100.14",
    spf: false,
    dkim: true,
    weight: 9,
    selector: "k1",
    spfDomain: "bounce.mailer.example.net",
  }, // newsletter service: DKIM aligned, SPF is its own
  {
    ip: "198.51.100.77",
    spf: true,
    dkim: false,
    weight: 5,
    selector: "s1",
    dkimDomain: "lists.example.net",
  }, // forwarder: SPF passes, its re-signed copy fails
  {
    ip: "203.0.113.66",
    spf: false,
    dkim: false,
    weight: 4,
    selector: "mail",
    spfDomain: "bounce.example.net",
    dkimDomain: "bulk-mailer.example.net",
  }, // spoofer
  {
    ip: "203.0.113.201",
    spf: false,
    dkim: false,
    weight: 2,
    spfDomain: "mta.example.net",
  }, // spoofer, unsigned
];
const REPORTERS = [
  { org: "google.com", email: "noreply-dmarc-support@google.com" },
  { org: "outlook.com", email: "dmarcreport@microsoft.com" },
  { org: "yahoo.com", email: "dmarchelp@yahooinc.com" },
];
const DOMAINS = [
  { name: "example.com", policy: "quarantine" },
  { name: "example.org", policy: "none" },
];
const DAYS = 14;

function dkimRow(s: Sender, header: string) {
  if (!s.dkim && !s.dkimDomain && !s.selector) return "";
  const sel = s.selector ? `<selector>${s.selector}</selector>` : "";
  return `<dkim><domain>${s.dkimDomain ?? header}</domain>${sel}<result>${s.dkim ? "pass" : "fail"}</result></dkim>`;
}

function reportEml(
  i: number,
  day: number,
  reporter: (typeof REPORTERS)[number],
  domain: (typeof DOMAINS)[number],
) {
  const end =
    Math.floor(Date.now() / 1000) - day * 86400 - 3600 * (1 + (i % 5));
  const begin = end - 86400;
  const id = `${reporter.org.split(".")[0]}-${domain.name}-${begin}`;
  const records = SENDERS.map((s, k) => {
    // Deterministic jitter, so two runs build the same dashboard.
    const count = Math.max(
      1,
      Math.round((s.weight * (6 + ((i * 7 + k * 5) % 9))) / 3),
    );
    const pass = s.spf || s.dkim;
    const disposition = pass
      ? "none"
      : domain.policy === "none"
        ? "none"
        : "quarantine";
    return `<record><row><source_ip>${s.ip}</source_ip><count>${count}</count><policy_evaluated><disposition>${disposition}</disposition><dkim>${s.dkim ? "pass" : "fail"}</dkim><spf>${s.spf ? "pass" : "fail"}</spf></policy_evaluated></row><identifiers><header_from>${domain.name}</header_from></identifiers><auth_results><spf><domain>${s.spfDomain ?? domain.name}</domain><result>${s.spf ? "pass" : "fail"}</result></spf>${dkimRow(s, domain.name)}</auth_results></record>`;
  }).join("\n");
  const xml = `<?xml version="1.0" encoding="UTF-8"?>
<feedback><version>1.0</version><report_metadata><org_name>${reporter.org}</org_name><email>${reporter.email}</email><report_id>${id}</report_id><date_range><begin>${begin}</begin><end>${end}</end></date_range></report_metadata><policy_published><domain>${domain.name}</domain><adkim>r</adkim><aspf>r</aspf><p>${domain.policy}</p><sp>${domain.policy}</sp><pct>100</pct></policy_published>
${records}
</feedback>`;
  const name = `${reporter.org}!${domain.name}!${begin}!${end}.xml`;
  return [
    `From: ${reporter.email}`,
    `To: dmarc@example.com`,
    `Subject: Report Domain: ${domain.name} Submitter: ${reporter.org} Report-ID: ${id}`,
    `Date: ${new Date(end * 1000).toUTCString()}`,
    `Message-ID: <${id}@${reporter.org}>`,
    `MIME-Version: 1.0`,
    `Content-Type: multipart/mixed; boundary="b"`,
    ``,
    `--b`,
    `Content-Type: application/xml; name="${name}"`,
    `Content-Disposition: attachment; filename="${name}"`,
    ``,
    xml,
    `--b--`,
    ``,
  ].join("\r\n");
}

let server: ChildProcess | undefined;
let work = "";

test.beforeAll(async () => {
  work = await mkdtemp(path.join(tmpdir(), "parse-dmarc-store-"));
  const maildir = path.join(work, "Maildir");
  await mkdir(path.join(maildir, "new"), { recursive: true });
  await mkdir(path.join(maildir, "cur"));
  await mkdir(path.join(maildir, "tmp"));
  let n = 0;
  for (let day = 0; day < DAYS; day++) {
    for (const reporter of REPORTERS) {
      for (const domain of DOMAINS) {
        // Not every receiver reports every day for the smaller domain.
        if (
          domain.name === "example.org" &&
          (day + reporter.org.length) % 3 === 0
        )
          continue;
        n++;
        await writeFile(
          path.join(maildir, "new", `r${n}.eml`),
          reportEml(n, day, reporter, domain),
        );
      }
    }
  }
  server = spawn(path.join(ROOT, "bin/parse-dmarc"), [], {
    env: {
      PATH: process.env.PATH ?? "",
      MAILDIR_PATH: maildir,
      DATABASE_PATH: path.join(work, "store.sqlite"),
      SERVER_HOST: "127.0.0.1",
      SERVER_PORT: String(PORT),
      LOG_LEVEL: "warn",
    },
    stdio: "inherit",
  });
  await expect
    .poll(
      async () =>
        (
          await fetch(`${BASE}/api/statistics`)
            .then((r) => r.json())
            .catch(() => ({}))
        ).total_reports ?? 0,
      {
        timeout: 30_000,
      },
    )
    .toBe(n);
});

test.afterAll(async () => {
  server?.kill();
  if (work) await rm(work, { recursive: true, force: true });
});

async function shot(page: Page, file: string) {
  await page.mouse.move(0, 0);
  await page.screenshot({ path: path.join(OUT, file) });
}

test("store images", async ({ page }) => {
  await mkdir(OUT, { recursive: true });
  await copyFile(
    path.join(ROOT, "public/android-chrome-512x512.png"),
    path.join(OUT, "logo-512.png"),
  );

  await page.goto("/");
  await expect(
    page.getByRole("heading", { name: "Recent Reports" }),
  ).toBeVisible();
  await expect(page.locator("tbody tr").first()).toBeVisible();
  await page.evaluate(() => document.fonts.ready);
  await shot(page, "01-dashboard.png");

  const scrollTo = (heading: string, offset: number) =>
    page.evaluate(
      ([text, off]) => {
        const h = [...document.querySelectorAll("h2")].find(
          (e) => e.textContent?.trim() === text,
        )!;
        window.scrollTo({
          top: window.scrollY + h.getBoundingClientRect().top - (off as number),
          behavior: "instant",
        });
      },
      [heading, offset],
    );

  // The failing sources: the two 203.0.113.x hosts that pass neither SPF nor DKIM.
  await scrollTo("Top Sending Sources", 80);
  await shot(page, "02-sources.png");

  await scrollTo("Recent Reports", 80);
  await shot(page, "03-reports.png");

  // One report down to its records.
  await page.locator("tbody tr", { hasText: "example.com" }).nth(1).click();
  await expect(page.locator(".drawer-root")).toBeVisible();
  await page.getByRole("button", { name: /^Records/ }).click();
  const failing = page.getByText("203.0.113.66").last();
  await expect(failing).toBeVisible();
  // The failing records, the first card whole just under the drawer header.
  await failing.evaluate((e) => {
    e.scrollIntoView({ block: "start", behavior: "instant" });
    for (let p = e.parentElement; p; p = p.parentElement) {
      if (
        p.scrollHeight > p.clientHeight &&
        getComputedStyle(p).overflowY !== "visible"
      ) {
        p.scrollTop -= 30;
        break;
      }
    }
  });
  await page.waitForTimeout(800);
  await shot(page, "04-report.png");

  await page.goto("/");
  await page.getByRole("button", { name: "DNS Generator" }).click();
  await expect(
    page.getByRole("heading", { name: "DMARC DNS Generator" }),
  ).toBeVisible();
  await page
    .getByPlaceholder("dmarc-reports@example.com")
    .fill("dmarc@example.com");
  await page
    .getByRole("button", { name: "Quarantine", exact: true })
    .first()
    .click();
  await page.waitForTimeout(800);
  await shot(page, "05-dns-generator.png");

  // The share image: the README's own tagline, in the dashboard's light theme.
  const logo = (
    await readFile(path.join(ROOT, "public/android-chrome-512x512.png"))
  ).toString("base64");
  const og = await page.context().newPage();
  await og.setViewportSize({ width: 1200, height: 630 });
  await og.setContent(`<!doctype html><html><head>
    <link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Inter:wght@400;600;700&display=swap">
    <style>
    * { box-sizing: border-box; }
    body { margin: 0; width: 1200px; height: 630px; padding: 0 96px; display: flex; align-items: center; gap: 64px;
      background: #f8fafc; color: #0f172a; font-family: Inter, sans-serif; border-top: 12px solid #4f46e5; }
    img { width: 220px; height: 220px; flex: none; }
    h1 { margin: 0 0 20px; font-size: 84px; font-weight: 700; letter-spacing: -0.02em; line-height: 1; }
    h2 { margin: 0 0 28px; font-size: 38px; font-weight: 600; line-height: 1.2; color: #1e293b; }
    p { margin: 0; font-size: 28px; line-height: 1.4; color: #64748b; }
  </style></head><body>
    <img src="data:image/png;base64,${logo}" alt="">
    <div><h1>Parse DMARC</h1>
      <h2>Read your DMARC aggregate reports in one dashboard.</h2>
      <p>One Go binary, SQLite, no Elasticsearch.<br>Open source, Apache-2.0.</p></div>
  </body></html>`);
  await og.evaluate(() => document.fonts.ready);
  await og.screenshot({ path: path.join(OUT, "og.png") });
});
