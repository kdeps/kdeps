// page.js URL NAME: opens the page, presses its button once, prints what a person sees
const {chromium}=require(process.env.PW+'/node_modules/playwright-core');
(async()=>{const [,,url,name]=process.argv;const b=await chromium.launch({channel:'chrome'});const p=await b.newPage({viewport:{width:1000,height:900}});
p.on('pageerror',e=>console.log('PAGEERROR',e.message));
await p.goto(url);const t=Date.now();const n=await p.locator('form button').count();
for(let i=0;i<n;i++){const x=p.locator('form button').nth(i);await x.click();await p.waitForTimeout(1500);console.log('while waiting:',(await p.locator('body').innerText()).split('\n').filter(l=>/\d+ s$|time|download/i.test(l)).join(' | ').slice(0,300));await p.waitForFunction(i=>!document.querySelectorAll('form button')[i].disabled,i,{timeout:900000});console.log('page answered after',Math.round((Date.now()-t)/1000),'s')}
console.log((await p.locator('body').innerText()).slice(0,3500));await p.screenshot({path:process.env.OUT+'/'+name+'.png',fullPage:true});await b.close()})().catch(e=>{console.log('PAGE FAILED',e.message);process.exit(0)})
