// Offline browser contract test. Only execute the two trusted embedded scripts.
const fs = require('node:fs'), path = require('node:path');
const assert = require('node:assert/strict'), vm = require('node:vm');
const read = name => fs.readFileSync(path.join(__dirname,'../internal/httpapi/web',name),'utf8');
const elements={}, events={}, storage=new Map();
const el=id=>elements[id]??={id,style:{setProperty(){}},dataset:{},value:'',clientWidth:820,
 querySelector(){return el('svg')},showModal(){this.open=true},setAttribute(){},focus(){},click(){}};
const document={body:el('body'),getElementById:el,addEventListener:(k,v)=>events[k]=v,createElement:el};
const click=dataset=>events.click({target:{closest:()=>({dataset})}});
const now=Date.now(), ts=new Date(now).toISOString();
const camera=[{name:'tempSensorValue',index:'1.1',value:20,unit:'celsius',oid:'.1.2',quality:'ok'}];
const printer=[{name:'prtMarkerLifeCount',index:'1.1',unit:'impressions',value:4567,quality:'ok',oid:'.1.3'},
 {name:'prtMarkerSuppliesLevel',description:'Black Cartridge HP CB540A',percent:6,value:60,unit:'items',index:'1.1',quality:'ok',oid:'.1.4'}];
let offline=false, empty=false, csv;
const fetch=async url=>{
 if(offline)throw Error('offline');
 const devices=['camera','printer'].map(id=>({id,last_seen:ts,series:id==='camera'?1:2}));
 const samples=(url.includes('printer')?printer:camera).map(metric=>({metric,ts}));
 const payload=url.endsWith('devices')?{devices:empty?[]:devices}:{samples};
 return {ok:true,json:async()=>payload};
};
const context=vm.createContext({document,window:{addEventListener(){}},fetch,URLSearchParams,AbortController,TextEncoder,Blob,URL:{createObjectURL(blob){csv=blob;return 'blob:test'},revokeObjectURL(){}},
 localStorage:{getItem:k=>storage.get(k),setItem:(k,v)=>storage.set(k,v)},setInterval(){},setTimeout,clearTimeout});
const run=src=>vm.runInContext(src,context);
for(const name of ['skins.js','dashboard.js'])run(read(name));
const settle=()=>new Promise(resolve=>setImmediate(resolve));
(async()=>{
 await settle();
 assert.match(el('metrics').innerHTML,/20<span>°C/);
 assert.match(el('chart').innerHTML,/<circle/);
 assert.equal(run('segments([[0,2],[60000,3],[180000,4],[240000,null],[300000,5]]).length'),3);
 for(let skin=0;skin<3;skin++){
  click({skin:String(skin)});
  for(const range of ['15','60','360','1440']){
   click({range});await settle();
   assert.match(el('chart').innerHTML,/<svg/);
   assert.doesNotMatch(el('chart').innerHTML,/NaN|undefined/);
  }
 }
 el('unit').onclick();
 assert.match(el('metrics').innerHTML,/68<span>°F/);
 click({device:'1'});await settle();
 assert.match(el('toners').innerHTML,/6%/);
 assert.match(el('metrics').innerHTML,/4,567/);
 assert.equal(el('unit').hidden,true);
 el('export').onclick();
 const data=await csv.text();
 assert.equal(data.split('\r\n').length,3);
 assert.match(data,/"4567","impressions"/);
 assert.match(data,/"60","items","6","ok"/);
 click({focus:'0'});
 assert.equal(el('graphTitle').textContent,'Lifetime impressions');
 click({details:'1'});
 assert.match(el('details').innerHTML,/CB540A/);
 printer[1].description='<img src=x>';
 await run('refresh()');
 assert.doesNotMatch(el('toners').innerHTML,/<img/);
 offline=true;await run('refresh()');
 assert.match(el('live').innerHTML,/Disconnected/);
 assert.equal(el('content').hidden,false);
 offline=false;empty=true;await run('refresh()');
 assert.equal(el('content').hidden,true);
 assert.match(el('message').textContent,/Waiting/);
 console.log('Live dashboard tests passed');
})().catch(err=>{console.error(err);process.exitCode=1});
