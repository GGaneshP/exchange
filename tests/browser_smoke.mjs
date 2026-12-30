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
  const mobile = website + "/auth/callback?state=android_" + "a".repeat(43) + "&code=" + "b".repeat(36);
  const response = await page.goto(mobile);
  assert.equal(response.status(), 200);
  assert.match(response.headers()["cache-control"], /no-store/);
  assert.equal(response.headers()["referrer-policy"], "no-referrer");
  const intent = await page.getByRole("link", {name:"Open Qbit Accounts"}).getAttribute("href");
  assert.ok(intent.endsWith("#Intent;scheme=qbitaccounts;package=com.qbitexchange.qbit_mobile.accounts;end"));
  for (const bad of ["&code=duplicate","&state=duplicate","&error=denied"]) {
    assert.equal((await page.goto(mobile + bad)).status(), 400);
    assert.equal(await page.locator("a").count(), 0);
  }
  await page.goto(website+"/auth/callback?state=web&code=fixture");
  await page.getByRole("button",{name:"Finish Google sign-in"}).waitFor();
  await page.goto(website+"/login");
  assert.equal(await page.getByLabel("Email address").isEnabled(),true);
  // Synthetic browser boundary. Only the gateway is mocked in this scenario.
  const attack='<img src=x onerror=window.xss=true>';
  await page.route("**/api/v1/**",async route=>{
    const req=route.request();
    const headers={"Access-Control-Allow-Origin":new URL(website).origin,"Access-Control-Allow-Credentials":"true","Access-Control-Allow-Headers":"Content-Type,X-Qbit","Access-Control-Allow-Methods":"GET,POST,PATCH"};
    if(req.method()==="OPTIONS")return route.fulfill({status:204,headers});
    if(req.url().endsWith("/auth/login")){
      assert.equal(req.headers()["x-qbit"],"1");
      return route.fulfill({headers,json:{authenticated:true}});
    }
    return route.fulfill({headers,json:{display_name:attack,email:"fixture@example.invalid",country:"IN",timezone:"Asia/Kolkata",status:"active",kyc:"not_submitted"}});
  });
  await page.getByLabel("Email address").fill("fixture@example.invalid");
  await page.locator("input[name=password]").fill("Synthetic-test1!");
  await page.getByRole("button",{name:"Sign in",exact:true}).click();
  await page.waitForURL("**/profile");
  await page.getByLabel("Full name").waitFor();
  assert.equal(await page.getByLabel("Full name").inputValue(),attack);
  assert.equal(await page.evaluate(()=>window.xss),undefined);
  await page.unroute("**/api/v1/**");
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
