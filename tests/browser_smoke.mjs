import { chromium } from "playwright";
import assert from "node:assert/strict";

const website = process.env.QBIT_WEBSITE_URL || "http://127.0.0.1:3000";
const trading = process.env.QBIT_TRADING_URL || "http://127.0.0.1:3001";
const admin = process.env.QBIT_ADMIN_URL || "http://127.0.0.1:3002";
const browser = await chromium.launch({
  headless: true,
  ...(process.env.QBIT_CHROMIUM_PATH ? { executablePath: process.env.QBIT_CHROMIUM_PATH } : {}),
});
try {
  const page = await browser.newPage({viewport:{width:1440,height:950}});
  const errors=[]; page.on("pageerror", error=>errors.push(error.message));
  await page.goto(website,{waitUntil:"networkidle"});
  await page.getByRole("heading",{name:/Markets move/}).waitFor();
  await page.goto(website+"/markets");
  await page.getByRole("button",{name:"MCX",exact:true}).click();
  assert.equal(await page.locator("tbody tr").count(),4);
  await page.getByRole("button",{name:"Switch to light theme"}).click();
  assert.equal(await page.locator("html").getAttribute("data-theme"),"light");
  await page.goto(website+"/login");
  assert.equal(await page.getByLabel("Email address").isEnabled(),true);
  await page.goto(trading,{waitUntil:"networkidle"});
  await page.locator("canvas").first().waitFor();
  await page.getByRole("button",{name:/GOLD Gold/}).click();
  await page.getByRole("heading",{name:/GOLD/}).waitFor();
  assert.equal(await page.getByRole("button",{name:"Buy disabled"}).isDisabled(),true);
  for (const route of ["dashboard","customers","markets","providers","finance","risk","health","audit"]) {
    await page.goto(admin+"/"+route);
    assert.ok(new URL(page.url()).pathname==="/login");
    await page.getByRole("heading",{name:"Administrator access"}).waitFor();
  }
  assert.equal(await page.getByRole("button",{name:"Sign in",exact:true}).isEnabled(),true);
  await page.setViewportSize({width:390,height:844});
  await page.goto(website,{waitUntil:"networkidle"});
  assert.ok(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1));
  await page.getByRole("button",{name:"Toggle navigation"}).click();
  await page.getByRole("link",{name:"Markets",exact:true}).waitFor();
  assert.deepEqual(errors,[]);
  console.log("Browser smoke PASS: responsive landing, market filter, dark/light theme, candlesticks, locked orders, all admin redirects, no JavaScript errors.");
} finally {
  await browser.close();
}
