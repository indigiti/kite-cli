"""Linux/Chromium end-to-end test using a fake local CLI; never real money."""
import tempfile,os,subprocess,time,re,json,shutil
from pathlib import Path
from playwright.sync_api import sync_playwright
root=Path(tempfile.mkdtemp(prefix='kp-test-')); mock=root/'kite';shutil.copy(Path(__file__).with_name('mock-kite.py'),mock);mock.chmod(0o755)
env={**os.environ,'PATH':str(root)+os.pathsep+os.environ['PATH'],'LOCALAPPDATA':str(root),'KP_TEST_ROOT':str(root)}
proc=subprocess.Popen(['/tmp/kiteplus-live-test'],env=env)
try:
 log=root/'KitePlus'/'livestream-startup.log';url=None
 for _ in range(100):
  if log.exists():
   m=re.search(r'TEST UI: (http://\S+)',log.read_text());
   if m:url=m.group(1);break
  time.sleep(.1)
 assert url,'No launch URL'
 with sync_playwright() as p:
  browser=p.chromium.launch(executable_path='/usr/bin/chromium',args=['--no-sandbox']);page=browser.new_page(viewport={'width':500,'height':900});errors=[];page.on('pageerror',lambda e:errors.append(str(e)));page.goto(url)
  page.wait_for_function("document.querySelector('#state').dataset.status==='ok'",timeout=30000)
  page.wait_for_function("document.querySelector('#chain button:not(:disabled)')!==null",timeout=30000)
  page.locator('#chain .atm .ce').click();page.wait_for_function("document.querySelector('#depthStatus').textContent.startsWith('Live')",timeout=20000)
  page.wait_for_function("document.querySelector('#buy').disabled===false",timeout=20000)
  assert 'R 0.00' in page.locator('#liveInfo').inner_text(),page.locator('#liveInfo').inner_text()
  assert float(page.locator('#pnl').inner_text().replace(',',''))>750
  print('PASS startup, catalogue, chain, streamed depth, tick P&L and split',flush=True)
  page.locator('#buy').click();page.wait_for_selector('#confirmTrade',state='visible');assert not (root/'mock-writes.jsonl').exists();page.locator('#dismiss').click();assert not (root/'mock-writes.jsonl').exists();print('PASS dry-run dismiss: no write',flush=True)
  page.locator('#buy').click();page.wait_for_selector('#confirmTrade',state='visible');page.locator('#confirmTrade').press('Enter');page.wait_for_function("document.querySelector('#message').textContent.includes('TEST2')",timeout=20000);page.wait_for_function("!document.querySelector('#preview').open",timeout=20000);assert len((root/'mock-writes.jsonl').read_text().splitlines())==1;print('PASS confirmed mock order and order ID',flush=True)
  page.locator('[data-tab=orders]').click();page.wait_for_function("document.querySelectorAll('#book tbody tr').length>=2",timeout=20000);before=page.locator('#book tbody tr').first.evaluate('(e)=>{e.dataset.testPreserve="yes";return e.dataset.testPreserve}');page.wait_for_timeout(1200);assert page.locator('#book tbody tr').first.get_attribute('data-test-preserve')=='yes';print('PASS incremental order rows',flush=True)
  page.locator('#chargeBuy').click();page.wait_for_function("document.querySelector('#proStatus').textContent.includes('Estimate only')",timeout=20000);page.locator('#proClose').click()
  page.locator('#basketOpen').click();page.get_by_role('button',name='Add current ticket').first.click();page.get_by_role('button',name='Prepare basket for explicit confirmation').click();page.wait_for_selector('#confirmTrade',state='visible');page.locator('#dismiss').click();assert len((root/'mock-writes.jsonl').read_text().splitlines())==1
  print('PASS charge estimate and basket review without additional write',flush=True)
  assert not errors,errors
  browser.close()
finally:
 proc.terminate();proc.wait(timeout=10);shutil.rmtree(root)
