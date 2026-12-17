// Invoked by dashboard_roles.py within a disposable stage. Fixed receipts only.
import {readFileSync, statSync} from 'node:fs'
import {resolve, sep} from 'node:path'
import {createRequire} from 'node:module'
import {strict as assert} from 'node:assert'
const require = createRequire(import.meta.url)
const local = 'playwright-core'
assert.equal(require(local + '/package.json').version,'1.66.0')
const {chromium} = require(local)
const {base, stage, owner, developers, approval, identity, drafts} = JSON.parse(readFileSync(0,'utf8'))
assert.match(base,/^http:\/\/127\.0\.0\.1:\d+$/)
assert.ok(['development','staging'].includes(stage))
const dist = resolve('dist')
const browser = await chromium.launch({channel:'chrome',args:[
  '--use-mock-keychain','--disable-background-networking','--disable-component-update',
  '--disable-sync','--disable-features=PreconnectToSearch'
]})
let errors = 0
async function pageFor(identity, target) {
  const page=await browser.newPage({serviceWorkers:'block',
    viewport:stage==='development'?{width:1380,height:900}:{width:390,height:844},
    colorScheme:stage==='development'?'light':'dark'})
  page.on('pageerror',()=>errors++)
  await page.route('**/*',route=>{
    const url=new URL(route.request().url())
    if(url.origin!==base)return route.abort()
    if(url.pathname.startsWith('/api/')||url.pathname.startsWith('/v1/'))return route.continue()
    let file=resolve(dist,'.'+url.pathname)
    if(!file.startsWith(dist+sep)||!statSync(file,{throwIfNoEntry:false})?.isFile()) file=resolve(dist,'index.html')
    return route.fulfill({path:file})
  })
  page.setDefaultTimeout(9000)
  if(identity){
    await page.goto(base+'/login')
    await page.fill('input[name=email]',identity.email)
    await page.fill('input[name=password]',identity.password)
    await page.click('button[type=submit]')
    await page.waitForURL(base+target+'**')
  }
  return page
}
const button=(page,name)=>page.getByRole('button',{name,exact:true})
async function commit(page,method,path,control){
  const [response]=await Promise.all([
    page.waitForResponse(r=>r.request().method()===method&&new URL(r.url()).pathname===path),
    control.click()
  ])
  assert.ok(response.ok())
  assert.equal((await response.json()).success,true)
  if(path.includes('/rules'))assert.ok(response.request().headers()['if-match'])
}
async function verifyDeveloper(dev,other){
  const page=await pageFor(dev,'/dashboard')
  const prefix='/dashboard/projects/'
  const api='/api/v1/projects/'+dev.project+'/database'
  const ui=base+prefix+dev.project+'/database/'
  const collection=dev.label+'_shared'
  await page.goto(base+'/admin/developers')
  await page.waitForURL(base+'/dashboard')
  assert.equal(await page.getByRole('heading',{name:'Developers',exact:true}).count(),0)
  console.log(dev.label+'-admin')
  const [response]=await Promise.all([
    page.waitForResponse(r=>new URL(r.url()).pathname==='/api/v1/projects/'+other.project),
    page.goto(base+prefix+other.project+'/database/rules')
  ])
  assert.ok([403,404].includes(response.status()))
  await page.getByText('Back to Dashboard',{exact:false}).first().waitFor()
  assert.equal(await button(page,'+ Add Collection Rules').count(),0)
  console.log(dev.label+'-foreign')
  await page.goto(ui+'rules')
  const edit=()=>page.getByText(collection,{exact:true}).locator('xpath=ancestor::div[.//button[normalize-space()="Edit"]][1]').getByRole('button',{name:'Edit',exact:true})
  await edit().click()
  const update=page.getByLabel('Update override: condition type',{exact:true})
  assert.equal(await update.inputValue(),'auth')
  await update.selectOption('deny')
  await commit(page,'PUT',api+'/rules',button(page,'Save Draft'))
  await page.reload()
  await edit().click()
  assert.equal(await update.inputValue(),'deny')
  await commit(page,'POST',api+'/rules/deploy',page.getByRole('button',{name:/Deploy v/}))
  await page.reload()
  await edit().click()
  assert.equal(await update.inputValue(),'deny')
  console.log(dev.label+'-rules')
  await page.goto(ui+'indexes')
  await button(page,'+ Legacy definition').click()
  await page.getByPlaceholder('idx_users_email').fill('idx_qa_label')
  await page.getByPlaceholder('users',{exact:true}).fill(collection)
  await page.getByPlaceholder('field path').first().fill('label')
  await commit(page,'POST',api+'/indexes',button(page,'Create Index'))
  await page.reload()
  await page.getByText('idx_qa_label',{exact:true}).first().waitFor()
  console.log(dev.label+'-index')
  await page.goto(base+prefix+dev.project+'/functions')
  await page.getByText('No qualified runtime is currently available.',{exact:true}).waitFor()
  assert.ok(await button(page,'Create function').isDisabled())
  console.log(dev.label+'-functions')
  // Only synthetic local projects. Payment validation must never send a request.
  const target=base+prefix+dev.project+'/'
  const endpointBuckets=base+'/api/v1/projects/'+dev.project+'/storage/buckets'
  // An unavailable list must never be presented as an empty project.
  await page.route(endpointBuckets,route=>route.abort(),{times:1})
  await page.goto(target+'storage/buckets')
  await button(page,'Retry').click()
  const name='qa-'+dev.label+'-local'
  const create=button(page,'Create')
  const newBucket=page.getByRole('button',{name:/New Bucket/})
  const bucketName=page.getByText('Name *',{exact:true}).locator('..').locator('input')
  await newBucket.click()
  await bucketName.fill(name)
  await page.getByLabel('Storage Limit',{exact:true}).selectOption('custom')
  const size=page.getByLabel('Size in GB')
  for(const bad of ['', '0', '-1', '100000000']){
    await size.fill(bad)
    assert.ok(await create.isDisabled())
  }
  await size.fill('1.5')
  const [created]=await Promise.all([
    page.waitForResponse(r=>r.request().method()==='POST'&&r.url()===endpointBuckets),
    create.click()
  ])
  assert.ok(created.ok())
  assert.equal(created.request().postDataJSON().quota_bytes,1610612736)
  const bucket=(await created.json()).data
  assert.equal(bucket.quota_bytes,1610612736)
  const row=page.getByText(name,{exact:true}).locator('xpath=ancestor::div[.//button[normalize-space()="Delete"]][1]')
  await row.waitFor()
  await page.reload()
  await row.getByText(/1\.5 GB/).waitFor()
  // Duplicate create is rejected by the real API and leaves the dialog editable.
  await newBucket.click()
  await bucketName.fill(name)
  const [duplicate]=await Promise.all([
    page.waitForResponse(r=>r.request().method()==='POST'&&r.url()===endpointBuckets),
    create.click()
  ])
  assert.ok([400,409,422].includes(duplicate.status()))
  await page.getByRole('alert').first().waitFor()
  await button(page,'Cancel').click()
  const url=endpointBuckets+'/'+bucket.id
  for(const [action,next] of [['Disable','Enable'],['Enable','Disable']]){
    const [updated]=await Promise.all([page.waitForResponse(r=>r.request().method()==='PATCH'&&r.url()===url),button(row,action).click()])
    assert.ok(updated.ok())
    await button(row,next).waitFor()
    await page.reload()
    await button(row,next).waitFor()
  }
  page.once('dialog',d=>d.dismiss())
  await button(row,'Delete').click()
  await row.waitFor()
  page.once('dialog',d=>d.accept())
  const [deleted]=await Promise.all([page.waitForResponse(r=>r.request().method()==='DELETE'&&r.url()===url),button(row,'Delete').click()])
  assert.ok(deleted.ok())
  await row.waitFor({state:'detached'})
  await newBucket.waitFor()
  assert.equal(await row.count(),0)
  const [list]=await Promise.all([page.waitForResponse(r=>r.url()===endpointBuckets&&r.request().method()==='GET'),page.reload()])
  assert.ok(list.ok())
  assert.ok(!((await list.json()).data??[]).some(b=>b.id===bucket.id))
  await newBucket.waitFor()
  assert.equal(await row.count(),0)
  console.log(dev.label+'-storage-lifecycle')
  for (const [section,submit,message,n] of [['ai/limits','Save Limits',/Limits saved successfully/,'632'],['media/settings','Save Changes',/Saved!/,'4']]){
    await page.goto(target+section)
    const limit=page.locator('input[type=number]').first()
    await limit.fill(n)
    if(section==='media/settings'){
      await page.getByText(/audio\/opus.*video\/VP8/).waitFor()
      const user=page.getByPlaceholder('Leave empty to keep current username')
      await user.fill('synthetic')
      await user.clear()
      const endpoint=base+'/api/v1/projects/'+dev.project+'/media/settings'
      let release
      const held=new Promise(resolve=>{release=resolve})
      await page.route(endpoint,async route=>{
        if(route.request().method()==='PUT')await held
        await route.fallback()
      })
      try{
        const [request]=await Promise.all([
          page.waitForRequest(r=>r.method()==='PUT'&&r.url()===endpoint),
          button(page,submit).click()
        ])
        const body=request.postDataJSON()
        for(const k of ['turn_username','turn_credential','turn_secret'])assert.ok(!Object.hasOwn(body,k))
        await button(page,'Saving…').waitFor()
        assert.ok(await limit.isDisabled())
        assert.ok(await user.isDisabled())
        assert.ok(await page.locator('fieldset button').last().isDisabled())
      }finally{
        release()
      }
    }else{
      await button(page,submit).click()
    }
    await page.getByText(message).first().waitFor()
    await page.reload()
    await limit.waitFor()
    assert.equal(await limit.inputValue(),n)
  }
  await page.goto(target+'payment/gateways')
  const selector=page.locator('select').filter({has:page.locator('option',{hasText:'Sandbox (testing)'})})
  await selector.selectOption('sandbox')
  assert.equal(await selector.inputValue(),'sandbox')
  let attempts=0
  page.on('request',r=>{if(['POST','PUT','PATCH','DELETE'].includes(r.method())&&r.url().includes('payment'))attempts++})
  await button(page,'Connect WaafiPay').click()
  await page.getByText('Merchant UID and API User ID are required.',{exact:true}).waitFor()
  assert.equal(attempts,0)
  console.log(dev.label+'-services')
  await page.close()
}
async function confirmPlan(){
  const page=await pageFor(identity,'/dashboard')
  const path='/projects/'+approval.project+'/management/plans/'+approval.id
  const plan=base+'/dashboard'+path
  const endpoint=base+'/api/v1'+path+'/confirm'
  let sent=0
  await page.route(endpoint,route=>{
    const req=route.request()
    assert.equal(req.method(),'POST')
    assert.deepEqual(req.postDataJSON(),approval.consent)
    assert.equal(++sent,1)
    return route.continue()
  })
  await page.goto(plan)
  await page.getByText(approval.consent.digest,{exact:true}).waitFor()
  const approve=button(page,'Approve plan')
  assert.ok(await approve.isDisabled())
  await page.getByRole('link',{name:'Leave without approving'}).click()
  await page.waitForURL(base+'/dashboard')
  assert.equal(sent,0)
  console.log(identity.label+'-leave')
  await page.goto(plan)
  await page.getByText(approval.consent.digest,{exact:true}).waitFor()
  const box=page.getByRole('checkbox')
  await box.focus()
  await page.keyboard.press('Space')
  for(const name of approval.consent.confirmation_names)await page.getByLabel('Type exactly: '+name,{exact:true}).fill(name)
  const [response]=await Promise.all([page.waitForResponse(endpoint),approve.click()])
  assert.ok(response.ok())
  assert.equal((await response.json()).success,true)
  await page.getByText('Plan approval recorded.',{exact:false}).waitFor()
  assert.equal(sent,1)
  console.log(identity.label+'-confirm')
  await page.close()
}
async function verifyDraft(dev,other){
  const page=await pageFor(dev,'/dashboard')
  const prefix='/dashboard/projects/'+dev.project+'/functions'
  const endpoint=base+'/api/v1/projects/'+dev.project+'/functions'
  const mark=phase=>console.log(dev.label+'-draft-'+phase)
  await page.goto(base+prefix)
  await button(page,'Create function').click()
  const name='draft-'+dev.label
  const form=page.getByRole('form',{name:'Create function'})
  await form.getByLabel('Function name').fill(name)
  await form.getByLabel('Description').fill(stage)
  mark('start')
  const [created]=await Promise.all([
    page.waitForResponse(r=>r.url()===endpoint&&r.request().method()==='POST'),
    button(form,'Create draft').click()
  ])
  mark('submit')
  assert.ok(created.ok())
  const record=(await created.json()).data
  assert.equal(record.project_id,dev.project)
  assert.equal(record.name,name)
  assert.equal(record.runtime_id,'browser-fixture')
  assert.equal(record.enabled,false)
  assert.equal(record.state,'draft')
  await page.getByText('Created '+name+'.',{exact:true}).waitFor()
  await page.reload()
  await page.getByRole('link',{name,exact:true}).waitFor()
  mark('saved')
  const foreign=base+'/api/v1/projects/'+dev.project+'/functions/'+record.id
  const own=await page.request.get(foreign,{maxRedirects:0})
  assert.equal(own.status(),200)
  assert.equal((await own.json()).data.id,record.id)
  await page.getByLabel('Function state').selectOption('enabled')
  await page.getByText('No matching functions.',{exact:true}).waitFor()
  await page.getByLabel('Function state').selectOption('draft')
  await page.getByRole('link',{name,exact:true}).waitFor()
  const second=await pageFor(other,'/dashboard')
  const otherAPI=base+'/api/v1/projects/'+other.project+'/functions'
  const permitted=await second.request.get(otherAPI,{maxRedirects:0})
  assert.equal(permitted.status(),200)
  assert.ok(!(await permitted.text()).includes(record.id))
  const denied=await second.request.get(foreign,{maxRedirects:0})
  assert.ok([403,404].includes(denied.status()))
  assert.ok(!(await denied.text()).includes(name))
  const [list]=await Promise.all([
    second.waitForResponse(r=>r.url().split('?')[0]===otherAPI&&r.request().method()==='GET'),
    second.goto(base+'/dashboard/projects/'+other.project+'/functions')
  ])
  assert.equal(list.status(),200)
  assert.ok(!(await list.text()).includes(record.id))
  await second.locator('section[aria-label="Project functions"][aria-busy="false"]').waitFor()
  await button(second,'Create function').waitFor()
  assert.equal(await second.getByRole('link',{name,exact:true}).count(),0)
  await second.close()
  mark('isolated')
  const stale=await pageFor(dev,'/dashboard')
  const settings=base+prefix+'/'+record.id+'/settings'
  await Promise.all([stale.goto(settings),page.goto(settings)])
  const description=p=>p.locator('form').filter({has:button(p,'Save description')}).locator('textarea')
  for(const p of [stale,page]){
    try{await description(p).waitFor()}catch{
      const reason=await p.evaluate(()=>['Verify project environment','Page unavailable','Function overview','Choose a project function','Function settings','Sign in'].findIndex(t=>document.body.innerText.includes(t)))
      mark('screen-'+(reason+1))
      throw new Error('missing settings')
    }
  }
  mark('opened')
  await description(stale).fill('obsolete')
  await description(page).fill(stage+' reviewed')
  const patch=async (p,label)=>{
    const [r]=await Promise.all([
      p.waitForResponse(r=>r.url()===foreign&&r.request().method()==='PATCH'),
      button(p,label).click()
    ])
    assert.ok(r.request().headers()['idempotency-key'])
    return r
  }
  mark('filled')
  const updated=await patch(page,'Save description')
  mark('status-'+updated.status())
  assert.equal(updated.status(),200)
  const current=(await updated.json()).data
  assert.equal(current.generation,record.generation+1)
  assert.equal(current.description,stage+' reviewed')
  mark('updated')
  const conflict=await patch(stale,'Save description')
  assert.equal(conflict.status(),409)
  assert.equal((await conflict.json()).error.code,'STATE_CONFLICT')
  await stale.getByRole('alert').first().waitFor()
  assert.equal(await description(stale).inputValue(),'obsolete')
  await stale.reload()
  await description(stale).waitFor()
  assert.equal(await description(stale).inputValue(),stage+' reviewed')
  mark('conflict')
  const activation=await patch(stale,'Enable function')
  assert.equal(activation.status(),503)
  assert.equal((await activation.json()).error.code,'SERVICE_UNAVAILABLE')
  await stale.getByRole('alert').first().waitFor()
  const after=await page.request.get(foreign,{maxRedirects:0})
  assert.equal(after.status(),200)
  const persisted=(await after.json()).data
  assert.equal(persisted.enabled,false)
  assert.equal(persisted.generation,current.generation)
  await stale.close()
  mark('activation-denied')
  await page.goto(base+prefix+'/'+record.id+'/configuration')
  const vars=page.getByLabel(/Nonsecret environment variables/)
  const value={CLIENT_CASE:dev.label}
  await vars.fill(JSON.stringify(value))
  const [configuration]=await Promise.all([
    page.waitForResponse(r=>r.url()===foreign+'/configurations'&&r.request().method()==='POST'),
    button(page,'Create configuration revision').click()
  ])
  assert.equal(configuration.status(),201)
  const createdConfig=(await configuration.json()).data
  assert.equal(createdConfig.revision,1)
  assert.equal(createdConfig.function_id,record.id)
  assert.deepEqual(createdConfig.environment_variables,value)
  mark('configuration')
  await page.reload()
  await page.getByText('Revision 1 · '+createdConfig.id,{exact:true}).waitFor()
  await vars.fill('{}')
  await button(page,'Load revision as draft (replaces unsaved edits)').click()
  await page.getByText(/Revision 1 loaded as an unsaved draft/).waitFor()
  assert.deepEqual(JSON.parse(await vars.inputValue()),value)
  mark('revision')
  await page.goto(base+'/dashboard/projects/'+dev.project+'/payment/gateways')
  const gateway=base+'/api/v1/projects/'+dev.project+'/payment/gateway'
  const user=page.getByPlaceholder('e.g. 1000216')
  const merchant=page.getByPlaceholder('e.g. M0910291')
  const label=dev.label==='node'?'1010101':'2020202'
  const synthetic=crypto.randomUUID()
  await merchant.fill('M'+label)
  await user.fill(label)
  await page.getByPlaceholder('Enter API Key').fill(synthetic)
  const save=async(create)=>{
    const [resp]=await Promise.all([
      page.waitForResponse(r=>r.url()===gateway&&r.request().method()==='POST'),
      button(page,create?'Connect WaafiPay':'Update Configuration').click()
    ])
    const request=resp.request().postDataJSON()
    assert.equal(request.environment,'sandbox')
    assert.ok(request.api_key===(create?synthetic:''))
    assert.ok(resp.ok())
    assert.ok(!(await resp.text()).includes(synthetic))
    await page.getByText(/Configuration saved. WaafiPay/).waitFor()
    assert.ok((await page.locator('input[type=password]').first().inputValue())==='')
    await page.reload()
    await button(page,'Update Configuration').waitFor()
    assert.equal(await merchant.inputValue(),'M'+label)
    assert.equal(await user.inputValue(),create?label:'3030303')
  }
  await save(true)
  mark('payment-created')
  await user.fill('3030303')
  await save(false)
  mark('payment-preserved')
  for (const [action,next] of [['Disable','Enable'],['Enable','Disable'],['Disable','Enable']]){
    const [r]=await Promise.all([
      page.waitForResponse(r=>r.url()===gateway+'/status'&&r.request().method()==='PATCH'),
      button(page,action).click()
    ])
    assert.ok(r.ok())
    await button(page,next).waitFor()
    await page.reload()
    await button(page,next).waitFor()
  }
  await page.close()
  mark('payment-disabled')
}
try{
  if(drafts)for(const dev of developers)await verifyDraft(dev,developers.find(p=>p!==dev))
  else if(approval)await confirmPlan()
  else {
  const guest=await pageFor()
  await guest.goto(base+'/admin/developers')
  await guest.waitForURL(base+'/login**')
  await guest.goto(base+'/dashboard/projects/'+developers[0].project+'/database/rules')
  await guest.waitForURL(base+'/login**')
  await guest.close()
  console.log('guest')
  const admin=await pageFor(owner,'/admin')
  await admin.goto(base+'/admin/developers')
  for(const dev of developers)await admin.locator('table').getByText(dev.email,{exact:true}).waitFor()
  console.log('owner')
  await verifyDeveloper(developers[0],developers[1])
  await verifyDeveloper(developers[1],developers[0])
  // Both management SDK sequences finished. Only the disposable stage's
  // synthetic users are present and the super-admin must remain signed in.
  await admin.goto(base+'/admin')
  const access=admin.getByRole('switch',{name:'Developer Login Access'})
  const updatePolicy=async enabled=>{
    await access.waitFor()
    assert.equal(await access.getAttribute('aria-checked'),String(!enabled))
    if(!enabled)admin.once('dialog',d=>d.accept())
    await commit(admin,'PUT','/api/v1/admin/developer-login',access)
    await admin.getByText('Developer Login Access is '+(enabled?'ON.':'OFF.'),{exact:true}).waitFor()
    await admin.reload()
    await access.waitFor()
    assert.equal(await access.getAttribute('aria-checked'),String(enabled))
  }
  const dev=developers[0]
  const previous=await pageFor(dev,'/dashboard')
  await previous.goto(base+'/dashboard/projects/'+dev.project+'/storage/buckets')
  await previous.getByRole('button',{name:/New Bucket/}).click()
  const deniedName='qa-revoked-write'
  await previous.getByText('Name *',{exact:true}).locator('..').locator('input').fill(deniedName)
  await updatePolicy(false)
  const buckets=base+'/api/v1/projects/'+dev.project+'/storage/buckets'
  const [expired]=await Promise.all([
    previous.waitForResponse(r=>r.url()===buckets&&r.request().method()==='POST'),
    button(previous,'Create').click()
  ])
  assert.equal(expired.status(),403)
  assert.equal((await expired.json()).error.code,'DEVELOPER_LOGIN_DISABLED')
  await previous.waitForURL(base+'/login**')
  await previous.fill('input[name=email]',dev.email)
  await previous.fill('input[name=password]',dev.password)
  const [blocked]=await Promise.all([
    previous.waitForResponse(r=>r.url()===base+'/api/v1/admin/login'),
    previous.click('button[type=submit]')
  ])
  assert.equal(blocked.status(),403)
  assert.equal((await blocked.json()).error.code,'DEVELOPER_LOGIN_DISABLED')
  await previous.close()
  await updatePolicy(true)
  const restored=await pageFor(dev,'/dashboard')
  const [after]=await Promise.all([
    restored.waitForResponse(r=>r.url()===buckets&&r.request().method()==='GET'),
    restored.goto(base+'/dashboard/projects/'+dev.project+'/storage/buckets')
  ])
  assert.ok(after.ok())
  assert.ok(!(await after.text()).includes(deniedName))
  await restored.getByRole('button',{name:/New Bucket/}).waitFor()
  await restored.close()
  await admin.close()
  console.log('developer-policy')

  }
  assert.equal(errors,0)
}finally{
  await browser.close()
}
