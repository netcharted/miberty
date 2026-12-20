'use strict';
const $=id=>document.getElementById(id);
let mode;
const shipped=/* skins:start */
[
  "version: 1\nname: \"Enterprise\"\nlayout:\n  view: report\n  sidebar: right\n  font: sans\n  radius: 9\n  padding: 22\nchart:\n  height: 230\n  stroke: 2\n  area: false\n  sparklines: false\ncolors:\n  background: \"#f3f6fa\"\n  panel: \"#ffffff\"\n  text: \"#172d46\"\n  muted: \"#526981\"\n  border: \"#dce4ed\"\n  accent: \"#155bb8\"\n  selected: \"#eaf2ff\"\n  healthy: \"#087758\"\n  warning: \"#a65404\"\n  offline: \"#bc334d\"\n  sensor1: \"#008375\"\n  sensor2: \"#205ed7\"\n  sensor3: \"#9536ae\"\n  grid: \"#e7edf4\"\n",
  "version: 1\nname: \"Homelab\"\nlayout:\n  view: dashboard\n  sidebar: left\n  font: sans\n  radius: 16\n  padding: 22\nchart:\n  height: 260\n  stroke: 2.2\n  area: true\n  sparklines: true\ncolors:\n  background: \"#0a1019\"\n  panel: \"#101a27\"\n  text: \"#eef4fb\"\n  muted: \"#9baec3\"\n  border: \"#233246\"\n  accent: \"#59e3cb\"\n  selected: \"#122f37\"\n  healthy: \"#56deb1\"\n  warning: \"#ffc266\"\n  offline: \"#ff8996\"\n  sensor1: \"#38d7c8\"\n  sensor2: \"#69aaff\"\n  sensor3: \"#c19aff\"\n  grid: \"#243548\"\n",
  "version: 1\nname: \"Operator\"\nlayout:\n  view: table\n  sidebar: left\n  font: mono\n  radius: 3\n  padding: 13\nchart:\n  height: 225\n  stroke: 1.4\n  area: false\n  sparklines: false\ncolors:\n  background: \"#0e1012\"\n  panel: \"#14171a\"\n  text: \"#f0f1ed\"\n  muted: \"#abb3ba\"\n  border: \"#31363b\"\n  accent: \"#ccf380\"\n  selected: \"#243021\"\n  healthy: \"#56deb1\"\n  warning: \"#ffc266\"\n  offline: \"#ff8996\"\n  sensor1: \"#38d7c8\"\n  sensor2: \"#69aaff\"\n  sensor3: \"#c19aff\"\n  grid: \"#2d3236\"\n"
]
/* skins:end */;
const views={report:'A',dashboard:'B',table:'C'};
const palette={background:'bg',panel:'panel',text:'ink',muted:'muted',border:'line',accent:'accent',selected:'on',healthy:'ok',warning:'warn',offline:'red',sensor1:'s1',sensor2:'s2',sensor3:'s3',grid:'grid'};
function parseSkin(text){
 if(typeof text!=='string'||new TextEncoder().encode(text).length>16384)throw Error('Skin exceeds 16 KiB.');
 const result=Object.create(null);
 const groups=['layout','chart','colors'];
 const fields={
  version:/^1$/, name:/^"[A-Za-z0-9][A-Za-z0-9 ._-]{0,39}"$/,
  'layout.view':/^(report|dashboard|table)$/, 'layout.sidebar':/^(left|right)$/,
  'layout.font':/^(sans|mono)$/, 'layout.radius':[0,24], 'layout.padding':[10,30],
  'chart.height':[160,420], 'chart.stroke':[1,5], 'chart.area':/^(true|false)$/,
  'chart.sparklines':/^(true|false)$/
 };
 for(const key of Object.keys(palette)) fields['colors.'+key]=/^"#[a-fA-F0-9]{6}"$/;
 let group='';
 text.replace(/^\uFEFF/,'').split(/\r?\n/).forEach((raw,n)=>{
  function fail(msg){throw Error('Line '+(n+1)+': '+msg)}
  if(!raw.trim()||/^ *#/.test(raw))return;
  const parts=/^(  )?([a-z][a-z0-9]*):(?: +("[^"]*"|[^ #"]+))? *(?:#.*)?$/.exec(raw);
  if(!parts||raw.includes('\t')||/[^ ]#/.test(raw.replace(/"[^"]*"/g,'Q').split(' #')[0]))fail('Expected a key, colon and value. Indent with two spaces.');
  const [,indent,key,val]=parts;
  if(!indent)group='';
  if(indent&&!group)fail('Unexpected indentation.');
  const path=group?group+'.'+key:key;
  if(Object.hasOwn(result,path))fail('Duplicate '+path+'.');
  if(!indent&&groups.includes(key)&&val===undefined){group=key;result[key]=true;return}
  if(!Object.hasOwn(fields,path))fail('Unknown field '+path+'.');
  const spec=fields[path];
  if(Array.isArray(spec)){
   const re=path==='chart.stroke'?/^[1-5](?:\.\d{1,2})?$/:/^(?:0|[1-9]\d*)$/;
   if(!re.test(val)||+val<spec[0]||+val>spec[1])fail(path+' must be '+spec[0]+'–'+spec[1]+'.');
   result[path]=Number(val);
  }else{
   if(val===undefined||!spec.test(val))fail('Invalid '+path+(group==='colors'?'. Use "#RRGGBB".':path==='name'?'. Use a double-quoted name, up to 40 letters, numbers, spaces or ._- .':'.'));
   result[path]=val.replaceAll('"','').trim();
  }
 });
 for(const path of Object.keys(fields))if(!Object.hasOwn(result,path))throw Error('Missing '+path+'.');
 return result
}
const base=shipped.map(parseSkin),storageKey='miberty.skins.v1';
const customs=new Map();
let applied=1,editorIndex=1,noticeTimer;
const canonical=name=>name.trim().toLowerCase();
function builtin(name){return base.findIndex(s=>canonical(s.name)===canonical(name))}
function stored(id){return typeof id==='number'?shipped[id]:customs.get(id)}
function readSettings(){
 try{
  const data=JSON.parse(localStorage.getItem(storageKey)||'{}');
  if(Array.isArray(data.items))for(const raw of data.items.slice(0,30)){
   try{const s=parseSkin(raw);if(builtin(s.name)<0)customs.set(canonical(s.name),raw)}catch{}
  }
  if([0,1,2].includes(data.selected)||customs.has(data.selected))applied=data.selected
 }catch{}
}
function saveSettings(){
 try{localStorage.setItem(storageKey,JSON.stringify({items:[...customs.values()],selected:applied}));return true}
 catch{return false}
}
function notify(message){
 clearTimeout(noticeTimer);$('notice').textContent=message;$('notice').hidden=false;
 noticeTimer=setTimeout(()=>$('notice').hidden=true,4600)
}
function paint(s,editing=false){
 mode=views[s['layout.view']];
 const b=document.body;
 b.className=mode+(editing?' editing':'');
 for(const [key,v] of Object.entries(palette))b.style.setProperty('--'+v,s['colors.'+key]);
 for(const [key,field] of [['radius','layout.radius'],['pad','layout.padding'],['height','chart.height']])b.style.setProperty('--'+key,s[field]+'px');
 Object.assign(b.dataset,{side:s['layout.sidebar'],font:s['layout.font'],spark:s['chart.sparklines'],area:s['chart.area']});
 skin=s;draw()
}
function selectDefault(i){
 applied=i;$('studio').hidden=true;paint(base[i]);if(!saveSettings())notify('Session only. Export YAML to keep a copy.')
}
function report(msg,error=false){
 $('response').textContent=msg;$('response').className=error?'warn':'muted'
}
function refreshMenu(){
 const select=$('library');select.replaceChildren();
 for(const id of [0,1,2,...customs.keys()]){
  const label=parseSkin(stored(id)).name;
  const opt=new Option((typeof id==='number'?'Built-in · ':'Custom · ')+label,String(select.options.length));
  opt.selected=id===editorIndex;select.add(opt)
 }
 $('remove').disabled=typeof editorIndex==='number'
}
function edit(id){
 editorIndex=id;refreshMenu();$('yaml').value=stored(id);paint(parseSkin(stored(id)),true);report('Preview · '+skin.name)
}
function cancelEditor(){
 $('studio').hidden=true;paint(parseSkin(stored(applied)));$('skins').focus()
}
function attempt(fn){
 try{const raw=$('yaml').value;fn(parseSkin(raw),raw)}catch(e){report(e.message,true)}
}
$('skins').onclick=()=>{
 if(!$('studio').hidden){cancelEditor();return}
 $('studio').hidden=false;edit(applied);$('library').focus()
};
$('library').onchange=()=>edit([0,1,2,...customs.keys()][$('library').selectedIndex]);
$('cancel').onclick=$('revert').onclick=cancelEditor;
document.addEventListener('keydown',e=>{if(e.key==='Escape'&&!$('studio').hidden&&!$('modal').open)cancelEditor()});
$('yaml').oninput=()=>report('Unsaved draft · Preview to validate');
$('duplicate').onclick=()=>attempt((s,raw)=>{
 let name=s.name.slice(0,32)+' copy',n=1;
 while(customs.has(canonical(name)))name=s.name.slice(0,30)+' copy '+(++n);
 $('yaml').value=raw.replace(/^name: +".*?"/m,'name: "'+name+'"');
 report('New draft · '+name);$('yaml').focus()
});
$('preview').onclick=()=>attempt(s=>{paint(s,true);report('Valid preview · '+s.name)});
$('apply').onclick=()=>attempt((s,raw)=>{
 const key=canonical(s.name),i=builtin(s.name);
 if(i>=0){
  if(Object.keys(s).some(k=>s[k]!==base[i][k]))throw Error('Built-in skin. Choose Duplicate or change the name.');
  applied=i
 }else{
  if(customs.has(key)&&key!==editorIndex&&!confirm('Replace the saved skin '+s.name+'?'))return;
  if(!customs.has(key)&&customs.size>=30)throw Error('30 skins saved. Remove one first.');
  customs.set(key,raw);applied=key
 }
 const saved=saveSettings();cancelEditor();notify(saved?'Applied · '+s.name:'Session only. Export YAML to keep this skin.')
});
$('remove').onclick=()=>{
 if(typeof editorIndex==='number'||!confirm('Delete the selected custom skin?'))return;
 customs.delete(editorIndex);if(applied===editorIndex)applied=1;
 const saved=saveSettings();edit(applied);if(!saved)report('Storage unavailable. Removed for this session only.',true)
};
$('importSkin').onclick=()=>$('pick').click();
$('pick').onchange=async()=>{
 const f=$('pick').files[0];if(!f)return;$('pick').value='';
 try{
  if(f.size>16384||! /\.ya?ml$/i.test(f.name))throw Error('Choose a .yaml or .yml file up to 16 KiB.');
  const raw=await f.text();if($('studio').hidden)return;
  const s=parseSkin(raw);$('yaml').value=raw;paint(s,true);report('Imported preview · '+s.name)
 }catch(e){report(e.message,true)}
};
$('exportSkin').onclick=()=>attempt((s,raw)=>{
 const url=URL.createObjectURL(new Blob([raw],{type:'application/yaml'}));
 const a=document.createElement('a');a.href=url;a.download=canonical(s.name).replaceAll(' ','-')+'.yaml';a.click();setTimeout(()=>URL.revokeObjectURL(url),2000)
});
let skin;
