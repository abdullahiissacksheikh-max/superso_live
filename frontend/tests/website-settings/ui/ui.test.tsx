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
