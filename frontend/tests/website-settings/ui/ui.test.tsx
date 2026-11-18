import assert from 'node:assert/strict';
import { test } from 'node:test';
import { renderToStaticMarkup } from 'react-dom/server';
import LoginPresentation from '../../../src/components/website/LoginPresentation';
import { defaultWebsiteSettings } from '../../../src/services/websiteSettings';
import { emptyPresentation, publicHref } from '../../../src/services/websitePresentation';

test('legacy settings render login and mandatory header CTA without empty sections',()=>{
 const html=renderToStaticMarkup(<LoginPresentation settings={defaultWebsiteSettings} assets={{}}><form /></LoginPresentation>);
 assert.ok(html.includes('aria-label="Sign In"'));assert.ok(html.includes('Welcome back'));assert.ok(!html.includes('class="website-public-section"'));
});
test('hidden founder, project, social and contact content is absent from preview',()=>{
 const p=emptyPresentation();p.founder.name='Hidden founder';p.projects=[{name:'Hidden project',description:'',image:'',url:'',tags:[],category:'',order:0,visible:false}];p.contact.email='hidden@example.test';p.social_links=[{kind:'website',label:'Hidden profile',url:'https://example.test',order:0,visible:false}];
 const html=renderToStaticMarkup(<LoginPresentation settings={{...defaultWebsiteSettings,presentation:p}} assets={{}} preview><form /></LoginPresentation>);
 assert.ok(!html.includes('Hidden'));assert.ok(!html.includes('hidden@example.test'));
});
test('visible text is escaped, links are safe, media is restricted and order is preserved',()=>{
 const p=emptyPresentation();p.founder={...p.founder,visible:true,name:'<script>fake()</script>',image:'photo'};
 p.social_links=[{kind:'website',label:'Unsafe',url:'javascript:alert(1)',visible:true,order:0},{kind:'github',label:'Example profile',url:'https://example.test/profile',visible:true,order:1}];
 p.expertise=[{title:'Second',description:'',icon:'<svg>',visible:true,order:2},{title:'First',description:'',icon:'code',visible:true,order:1}];
 const html=renderToStaticMarkup(<LoginPresentation settings={{...defaultWebsiteSettings,presentation:p}} assets={{photo:'https://untrusted.test/photo.png'}}><form /></LoginPresentation>);
 assert.ok(!html.includes('<script>'));assert.ok(html.includes('&lt;script&gt;fake()'));assert.ok(!html.includes('untrusted.test'));assert.ok(!html.includes('javascript:'));assert.ok(html.includes('rel="noopener noreferrer"'));assert.ok(html.includes('target="_blank"'));assert.ok(html.indexOf('First')<html.indexOf('Second'));
});
test('URL validation rejects scripts, credentials, insecure URLs and unapproved anchors',()=>{
 for(const url of ['javascript:alert(1)','data:text/html,x','http://example.test','https://user:pass@example.test','//example.test','#unknown','https://example.test/\\bad'])assert.equal(publicHref(url,false,true),undefined);
 assert.equal(publicHref('#founder',false,true),'#founder');assert.equal(publicHref('mailto:hello@example.test',true),'mailto:hello@example.test');
});
for(const theme of ['dark','light'] as const)test(`${theme}: hidden optional header preserves login and includes the visible CTA label in its accessible name`,()=>{
 const p=emptyPresentation();p.header.sign_in_label='Enter workspace';
 const html=renderToStaticMarkup(<LoginPresentation settings={{...defaultWebsiteSettings,theme,presentation:p}} assets={{}}><form /></LoginPresentation>);
 assert.ok(html.includes('aria-label="Enter workspace — Sign In"'));assert.ok(html.includes('href="#developer-login"'));assert.ok(html.includes('>Enter workspace</a>'));
});

test('secondary CTA renders when it is the only hero field and contact is configured',()=>{
 const p=emptyPresentation();p.hero.secondary_cta='Contact the platform';p.contact.visible=true;p.contact.email='hello@example.test';
 const html=renderToStaticMarkup(<LoginPresentation settings={{...defaultWebsiteSettings,presentation:p}} assets={{}}><form /></LoginPresentation>);
 assert.ok(html.includes('href="#contact">Contact the platform</a>'));
});

import { act, StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { WebsiteFavicon, PublishedWebsiteProvider } from '../../../src/components/website/PublishedWebsite';
import { websiteSettingsService } from '../../../src/services/websiteSettings';

test('favicon preloads approved assets, versions the URL, survives bad images and restores the default',async()=>{
 const link=document.createElement('link');link.rel='icon';link.href='/favicon.svg';document.head.append(link);
 const original=window.Image;const pending: {src:string;onload:null|(()=>void);onerror:null|(()=>void)}[]=[];
 window.Image=class { src='';onload=null;onerror=null;referrerPolicy='';constructor(){pending.push(this);} } as unknown as typeof Image;
 const el=document.createElement('div');document.body.append(el);const root=createRoot(el);
 const show=async(id:string,url?:string)=>{await act(async()=>{root.render(<WebsiteFavicon published={{settings:{...defaultWebsiteSettings,favicon:id},assets:url?{[id]:url}:{}}}/>);});};
 try{
  await show('safe','https://res.cloudinary.com/test/image/upload/f_png,c_fit,w_64,h_64/a.png');
  assert.equal(link.getAttribute('href'),'/favicon.svg','default stays until successful decode');
  assert.ok(pending[0].src.endsWith('?v=safe'));await act(async()=>{pending[0].onload?.();});
  assert.equal(link.type,'image/png');assert.ok(link.href.includes('?v=safe'));
  await show('bad','https://res.cloudinary.com/test/image/upload/f_png,c_fit,w_64,h_64/missing.png');
  await act(async()=>{pending[1].onerror?.();});assert.equal(link.getAttribute('href'),'/favicon.svg');
  await show('unsafe','https://untrusted.test/icon.png');assert.equal(pending.length,2);assert.equal(link.getAttribute('href'),'/favicon.svg');
  await show('');assert.equal(link.type,'image/svg+xml');
 }finally{await act(async()=>root.unmount());el.remove();link.remove();window.Image=original;}
});
test('published config is fetched once in StrictMode and draft changes cannot update the document icon',async()=>{
 const original=websiteSettingsService.publicConfig;let requests=0;websiteSettingsService.publicConfig=async()=>{requests++;return {settings:defaultWebsiteSettings,assets:{}};};
 const el=document.createElement('div');document.body.append(el);const root=createRoot(el);
 try{await act(async()=>root.render(<StrictMode><PublishedWebsiteProvider><p>public content</p></PublishedWebsiteProvider></StrictMode>));assert.equal(requests,1);await act(async()=>window.dispatchEvent(new Event('superso:website-draft')));assert.equal(requests,1);await act(async()=>window.dispatchEvent(new Event('superso:website-published')));assert.equal(requests,2);}finally{await act(async()=>root.unmount());el.remove();websiteSettingsService.publicConfig=original;}
});

test('logo-only identity has accessible names and visible text fallbacks after image failure',async()=>{
 const p=emptyPresentation();p.header.visible=true;
 const el=document.createElement('div');document.body.append(el);const root=createRoot(el);
 try{
  await act(async()=>root.render(<LoginPresentation settings={{...defaultWebsiteSettings,name:'',logo:'main',presentation:p,logo_dimensions:{header_width:240,header_height:64,login_width:360,login_height:96}}} assets={{main:'https://res.cloudinary.com/test/image/upload/main.png'}}><form/></LoginPresentation>));
  assert.equal(el.querySelectorAll('img[alt="Superso Live"]').length,2);
  assert.ok(!el.textContent?.includes('Superso Live'),'no redundant visible brand label');
  assert.equal((el.querySelector('.website-login') as HTMLElement).style.getPropertyValue('--header-logo-width'),'240px');
  await act(async()=>{for(const img of el.querySelectorAll('img'))img.dispatchEvent(new Event('error'));});
  assert.ok(el.querySelector('.website-public-identity')?.textContent?.includes('Superso Live'));
  assert.ok(el.querySelector('.website-login__identity')?.textContent?.includes('Superso Live'));
 }finally{await act(async()=>root.unmount());el.remove();}
});
test('configured Contact suppresses the automatic CTA; menu supports focus, Escape and outside dismissal',async()=>{
 const p=emptyPresentation();p.header.visible=true;p.header.contact_visible=true;p.contact.visible=true;p.contact.email='example@example.test';
 p.header.navigation=[{kind:'website',label:'Contact',url:'#contact',visible:true,order:0}];
 const el=document.createElement('div');document.body.append(el);const root=createRoot(el);
 try{
  await act(async()=>root.render(<LoginPresentation settings={{...defaultWebsiteSettings,presentation:p}} assets={{}}><form/></LoginPresentation>));
  assert.equal(el.querySelector('.website-public-desktop-contact'),null);
  assert.equal(el.querySelectorAll('nav[aria-label="Public navigation"] a').length,1);
  const trigger=el.querySelector('.website-public-menu-trigger') as HTMLButtonElement;
  const panel=el.querySelector('.website-public-menu')!;
  assert.equal(trigger.getAttribute('aria-expanded'),'false');assert.ok(panel.hasAttribute('inert'));
  await act(async()=>trigger.click());assert.equal(trigger.getAttribute('aria-expanded'),'true');
  assert.equal(document.activeElement,panel.querySelector('a'));
  await act(async()=>document.dispatchEvent(new window.KeyboardEvent('keydown',{key:'Escape',bubbles:true})));
  assert.equal(trigger.getAttribute('aria-expanded'),'false');assert.equal(document.activeElement,trigger);
  await act(async()=>trigger.click());await act(async()=>document.body.dispatchEvent(new Event('pointerdown',{bubbles:true})));
  assert.equal(trigger.getAttribute('aria-expanded'),'false');
 }finally{await act(async()=>root.unmount());el.remove();}
});
