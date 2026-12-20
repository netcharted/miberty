const fs=require('node:fs'),assert=require('node:assert/strict');
const code=fs.readFileSync(require('node:path').join(__dirname,'dashboard.html'),'utf8').split('<script>')[1].split('</script>')[0];
const els={},events={};
let file;
const localStorage={getItem(k){return this[k]},setItem(k,v){this[k]=v}};
const Option=class {constructor(label,id){this.label=label;this.id=id}};
const document={body:{dataset:{},style:{setProperty(k,v){this[k]=v}}},createElement:()=>({click(){}}),addEventListener:(k,f)=>events[k]=f,getElementById(id){return els[id]??={hidden:true,options:[],replaceChildren(){this.options=[]},add(o){this.options.push(o)},focus(){},clientWidth:850,value:'',firstChild:{},style:{},showModal(){this.open=true},close(){this.open=false},querySelector(){return null}}}};
const window={addEventListener(){}},URL={createObjectURL:b=>{file=b},revokeObjectURL(){}};
const click=dataset=>events.click({target:{closest:()=>({dataset})}});
eval(code+`
assert.equal(skin.name,'Homelab');
assert(isHP());
if(process.env.MIBERTY_CHECK_FIXTURE){
 const path=require('node:path'),root=path.resolve(__dirname,'../..');
 const input=['hp-cp1518ni','hp-cp1518ni-supplies'].map(n=>fs.readFileSync(path.join(root,'testdata',n+'.txt'),'utf8')).join('');
 const actual=require('node:child_process').execFileSync(process.env.MIBERTY_BIN||path.join(root,'bin/miberty'),['-metrics-walk'],{input,encoding:'utf8'});
 assert.deepEqual(hpSnapshot,JSON.parse(actual));
}
for(const mode of ['A','B','C']){
 click({mode});assert($('plotPanel').hidden);
 assert.deepEqual(cartridges.map(m=>Math.round(m.percent)),[6,69,69,68]);
 assert($('toners').innerHTML.includes('CB543A'));
 click({toner:2});assert($('details').innerHTML.includes('.9.1.3'));
 $('close').onclick();
}
$('export').onclick();
file.text().then(txt=>{assert(txt.includes('CB540A,gauge,173199,items,2886654,6.00'));assert(txt.includes('4591,impressions'));assert.equal(txt.trim().split('\\n').length,6)});
click({device:0});click({mode:'B'});assert(!$('plotPanel').hidden);
$('skins').onclick();assert.equal($('library').options.length,3);
$('duplicate').onclick();
$('yaml').value=$('yaml').value.replace('Homelab copy','Ocean').replace('#59e3cb','#ffaabb').replace('sidebar: left','sidebar: right');
$('preview').onclick();assert.equal(document.body.style['--accent'],'#ffaabb');assert.equal(document.body.dataset.side,'right');
$('cancel').onclick();assert.equal(skin.name,'Homelab');
$('skins').onclick();
$('yaml').value=shipped[0].replace('Enterprise','Dawn');
$('apply').onclick();assert.equal(skin.name,'Dawn');assert.equal(customs.size,1);
readSettings();assert.equal(applied,'dawn');
$('skins').onclick();
for(const raw of [shipped[0]+'bad: true',shipped[1]+'version: 1',shipped[2].replace('225','999'),shipped[1].replace('#59e3cb','url(x)'),shipped[1].replace('Homelab','<script>'),shipped[1].replace('dashboard','*anchor'),'a'.repeat(16385),'']){
 assert.throws(()=>parseSkin(raw));
 $('yaml').value=raw;$('preview').onclick();assert.equal(skin.name,'Dawn');
}
$('cancel').onclick();click({mode:'B'});
assert.deepEqual(series.map(r=>r.at(-1).v),[35,20,43]);
for (let w of [260,680,1100]){
 $('chart').clientWidth=w;
 for(let m of ['A','B','C']){
 click({mode:m});
 for(let h of [1,6,24,168]){
 click({hours:h});
 for(let id of [0,2,6]){
 click({device:id});
 assert.equal(series[0].length,12*h+1);
 assert(!/NaN|Infinity|undefined/.test($('chart').innerHTML));
 if(id===6)assert.equal(series[0].at(-1).v,null);
 }
 }
 }
}
click({device:0});click({hours:6});click({series:1});click({mode:'B'});assert(hidden.has(1));assert.equal(hours,6);
$('unit').onclick();assert.equal(format(20),'68');assert.equal(format(null),'—');
click({sensor:0});assert($('details').innerHTML.includes('368.4.1.3.1.3.1.1'));
click({only:0});assert.equal(hidden.size,2);
click({device:8});
for(const m of ['A','B','C']){
 click({mode:m});
 for(const h of [1,6,24,168]){
  click({hours:h});
  for(const i of [0,1]){
   click({series:i});
   assert.equal(series[i].at(-1).v,[12480,8944][i]);
   assert.equal(format(12480),'12480');
   assert.equal(hidden.size,1);
   assert(growth(series[i])>0);
   assert(!/NaN|undefined|°/.test($('chart').innerHTML));
   assert.equal($('unit').style.display,'none');
  }
 }
}
assert.equal(growth([{v:9},{v:2}]),null);
assert.equal(growth([{v:0},{v:null}]),null);
assert.equal(growth([{v:0},{v:0}]),0);
click({sensor:1});
assert($('details').innerHTML.includes('43.10.2.1.3.2.1'));
click({only:1});
$('export').onclick();
file.text().then(txt=>{assert(txt.includes('counter32,8944,sheets'));assert(txt.includes('counter32,12480,impressions'));assert(!txt.includes('°'))});
click({device:0});click({hours:6});
assert.equal(format(20),'68');
click({filter:'issues'});assert.equal($('count').textContent,'3 / 10');
$('export').onclick();
`);
file.text().then(txt=>{assert.equal(txt.trim().split('\n').length,220);assert.equal(txt.match(/fixture/g).length,3);console.log('Skin round-trip, preview, cancel, rejection, 60 chart configurations, fixture, gaps, filters, units, sensor details, CSV passed')})
