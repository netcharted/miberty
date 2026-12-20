'use strict';
const icons={
printer:'M6 9V3h12v6M6 17H2V9h20v8h-4M6 14h12v7H6z M17 11h2',
camera:'M3 6h18v4H3z M5 10a7 7 0 0 0 14 0 M15 13a3 3 0 1 1-6 0 3 3 0 1 1 6 0',
switch:'M2 6h20v12H2z M5 10h2m2 0h2m2 0h2m2 0h2M5 14h2m2 0h2m2 0h2m2 0h2',
storage:'M4 3h16v18H4z M9 3v18m6-18v18M6.5 15v2m5.5-2v2m5.5-2v2',
server:'M3 3h18v7H3z M3 14h18v7H3z M6 6.5h1m3 0h1m-5 11h1m3 0h1',
alert:'M5 10a7 7 0 0 1 14 0v4l2 3H3l2-3zm5 10h4',
info:'M12 11v6m0-11v1M22 12a10 10 0 1 1-20 0 10 10 0 1 1 20 0'};
function icon(type,size=20){return '<svg width="'+size+'" height="'+size+'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="'+icons[type]+'"/></svg>'}

// Keep the last successful snapshot visible through transient API errors.
let devices=[], selected='', snapshot=null, minutes=15, fahrenheit=false;
let focusOID='', pending=null, failed=false;
const ranges=[15,60,360,1440];
const esc=value=>String(value??'').replace(/[&<>"']/g,ch=>'&#'+ch.charCodeAt(0)+';');
const utc=t=>new Date(t).toISOString().slice(11,19);
const date=t=>new Date(t).toISOString().slice(5,16).replace('T',' ');
const stale=t=>Date.now()-Date.parse(t)>150000;
const isSupply=m=>m.name==='prtMarkerSuppliesLevel';
const isTemp=m=>m.unit==='celsius';
const unit=m=>isTemp(m)?(fahrenheit?'°F':'°C'):isSupply(m)?'%':m.unit;
function number(m){
 if(!m||m.quality!=='ok'||!Number.isFinite(m.value))return null;
 if(isSupply(m))return Number.isFinite(m.percent)?m.percent:null;
 return isTemp(m)&&fahrenheit?m.value*1.8+32:m.value;
}
function format(m){
 const v=number(m);
 return v===null?'—':Number(v.toFixed(1)).toLocaleString('en-US');
}
function label(m){
 if(isTemp(m))return 'Sensor '+m.index;
 if(isSupply(m))return (m.description||'Supply '+m.index).split(' Cartridge')[0];
 if(m.name==='prtMarkerLifeCount')return 'Lifetime '+m.unit;
 return m.name+' '+m.index;
}
function color(m,i){
 if(isSupply(m)){
  const colors={black:'#8994a3',cyan:'#16b5df',magenta:'#ed529d',yellow:'#e8b62f'};
  const key=label(m).toLowerCase();
  if(Object.hasOwn(colors,key))return colors[key];
 }
 return 'var(--s'+(i%3+1)+')';
}
function chip(state,label){
 return '<span class="chip '+state+'"><i class="dot"></i>'+esc(label)+'</span>';
}
function button(action,i,text,active){
 return '<button data-'+action+'="'+i+'" aria-pressed="'+active+'" class="'+(active?'active':'')+'">'+esc(text)+'</button>';
}
function list(){
 $('count').textContent=devices.length;
 const query=$('query').value.trim().toLowerCase();
 $('list').innerHTML=devices.map((d,i)=>{
  if(!d.id.toLowerCase().includes(query))return '';
  const current=d.id===selected, old=stale(d.last_seen);
  const type=/printer/i.test(d.id)?'printer':/cam/i.test(d.id)?'camera':'server';
  return `<button class="dev ${current?'active':''}" data-device="${i}" aria-pressed="${current}">
    <span class="box">${icon(type)}</span><span>${esc(d.id)}<small>${d.series} series · ${old?'Stale':utc(d.last_seen)+' UTC'}</small></span>
    <i class="dot ${old?'warn':'ok'}" title="${old?'Stale':'Recent'}"></i></button>`;
 }).join('')||'<p class="description">'+(query?'No matches':'No devices yet')+'</p>';
}
function points(m){
 return snapshot.history.filter(s=>s.metric.oid===m.oid).map(s=>[Date.parse(s.ts),number(s.metric)]);
}
function segments(rows){
 const result=[];
 let current=[];
 for(const p of rows){
  if(p[1]===null||(current.length&&p[0]-current.at(-1)[0]>90000))current=[];
  if(p[1]===null)continue;
  if(!current.length)result.push(current);
  current.push(p);
 }
 return result;
}
function spark(m){
 if(skin['chart.sparklines']!=='true')return '';
 const data=points(m), values=data.map(p=>p[1]).filter(v=>v!==null);
 if(!values.length)return '';
 const lo=Math.min(...values),span=Math.max(1,Math.max(...values)-lo);
 return '<svg class="spark" viewBox="0 0 100 34" aria-hidden="true">'+segments(data).map(line=>{
  const coords=line.map(([t,v])=>[3+94*(t-snapshot.start)/(snapshot.end-snapshot.start),29-24*(v-lo)/span]);
  const [x,y]=coords.at(-1);
  return `<polyline points="${coords.join(' ')}" fill="none" stroke="var(--color)" stroke-width="1.6"/><circle cx="${x}" cy="${y}" r="2.4" fill="var(--color)"/>`;
 }).join('')+'</svg>';
}
function draw(){
 $('modes').innerHTML=base.map((s,i)=>button('skin',i,s.name,skin.name===s.name)).join('');
 list();
 $('live').innerHTML=failed?chip('off','Disconnected'):!snapshot?'Waiting':chip(devices.some(d=>stale(d.last_seen))?'warn':'ok',devices.some(d=>stale(d.last_seen))?'Stale':'Live');
 $('summary').textContent='Refresh every 30 seconds · '+devices.reduce((n,d)=>n+d.series,0)+' series';
 $('foot').textContent=skin.name+' · Whisper';
 $('content').hidden=!snapshot;
 if(!snapshot)return;
 const latest=snapshot.latest;
 const old=latest.some(s=>stale(s.ts)),bad=latest.some(s=>s.metric.quality!=='ok');
 const updated=Math.max(...latest.map(s=>Date.parse(s.ts)));
 const state=failed?chip('off','Cached'):old?chip('warn','Stale'):bad?chip('warn','Check readings'):chip('ok','Live');
 $('heading').innerHTML=`<div class="between intro"><div><h1>${esc(selected)} ${state}</h1><p>${latest.length} series · Last observation ${date(updated)} UTC</p></div></div>`;
 const cards=[],bars=[];
 latest.forEach(({metric:m,ts},i)=>{
  const c=color(m,i),active=focusOID===m.oid;
  if(isSupply(m)){
   const pct=number(m);
   bars.push(`<button class="supply" data-focus="${i}" aria-pressed="${active}">
    <span>${esc(label(m))}<small>${esc(m.description?.split(' HP ')[1]||m.index)}</small></span>
    <span class="track"><span style="width:${Math.min(100,Math.max(0,pct??0))}%;background:${c}"></span></span>
    <strong class="${pct!=null&&pct<10?'warn':''}">${format(m)}${pct===null?'':'%'}</strong></button>`);
  }else{
   cards.push(`<button class="metric ${active?'active':''}" style="--color:${c}" data-focus="${i}" aria-pressed="${active}">
    <span class="row"><i class="line"></i>${esc(label(m))}</span>
    <strong>${format(m)}<span>${isTemp(m)?unit(m):''}</span></strong>
    <small>${stale(ts)?'Stale · ':''}${m.quality==='ok'?utc(ts)+' UTC':esc(m.quality)}</small>${spark(m)}</button>`);
  }
 });
 $('metrics').className='metrics'+(cards.length===1?' single':'');
 $('metrics').hidden=!cards.length;
 $('metrics').innerHTML=cards.join('');
 $('toners').hidden=!bars.length;
 $('toners').innerHTML='<h2>Remaining toner</h2>'+bars.join('');
 $('tableTitle').textContent='Latest readings';
 $('inventory').innerHTML='<table><thead><tr><th>Metric</th><th>Index</th><th>Value</th><th>Quality</th><th>UTC</th><th>Details</th></tr></thead><tbody>'+
 latest.map(({metric:m,ts},i)=>`<tr><td><i class="dot" style="color:${color(m,i)}"></i>${esc(label(m))}</td><td>${esc(m.index)}</td>
 <td>${format(m)} ${esc(unit(m))}</td><td class="${m.quality==='ok'&&!stale(ts)?'ok':'warn'}">${esc(m.quality)}${stale(ts)?' · stale':''}</td>
 <td>${utc(ts)}</td><td><button data-details="${i}">OID ↗</button></td></tr>`).join('')+'</tbody></table>';
 $('ranges').innerHTML=ranges.map(n=>button('range',n,n<60?n+'m':n/60+'h',minutes===n)).join('');
 $('unit').hidden=!latest.some(s=>isTemp(s.metric));
 $('unit').textContent=fahrenheit?'°F':'°C';
 $('export').disabled=!snapshot.history.length;
 plot();
}

function plot(){
 if(!snapshot)return;
 const box=$('chart'),{latest,start,end}=snapshot;
 const metrics=latest.map(s=>s.metric);
 const selectedMetric=metrics.find(m=>m.oid===focusOID);
 const first=selectedMetric||metrics.find(isSupply)||metrics[0];
 const show=metrics.map((m,i)=>({m,i,c:color(m,i),data:points(m)}))
  .filter(s=>selectedMetric?s.m===first:unit(s.m)===unit(first));
 $('graphTitle').textContent=isTemp(first)?'Temperature history':isSupply(first)?'Toner history':label(first);
 $('period').textContent=date(start)+' – '+date(end)+' UTC';
 $('legend').innerHTML=metrics.map((m,i)=>`<button data-focus="${i}" aria-pressed="${show.some(s=>s.m===m)}"><i class="dot" style="background:${color(m,i)}"></i>${esc(label(m))}</button>`).join('');
 const values=show.flatMap(s=>s.data.map(p=>p[1])).filter(v=>v!==null);
 $('explain').textContent=values.length+' readings · '+unit(first)+(snapshot.truncated?' · Partial history':' · 1 min');
 if(!values.length){
  box.innerHTML='<p class="nothing">No valid readings in this range.</p>';
  return;
 }
 const W=Math.max(box.clientWidth,230),H=W<500?205:skin['chart.height'];
 const L=isTemp(first)||isSupply(first)?39:68,R=W-12,T=13,B=H-29;
 const min=Math.min(...values),max=Math.max(...values);
 const pad=Math.max(1,(max-min)*.12);
 const lo=isSupply(first)?0:Math.floor(min-pad),hi=isSupply(first)?100:Math.ceil(max+pad);
 const x=t=>L+(R-L)*(t-start)/(end-start);
 const y=v=>B-(B-T)*(v-lo)/(hi-lo);
 let svg=`<svg viewBox="0 0 ${W} ${H}" role="img" tabindex="0" aria-label="${esc($('graphTitle').textContent)}. Use arrow keys to inspect readings.">`;
 const ticks=Math.min(4,hi-lo);
 for(let j=0;j<=ticks;j++){
  const v=Math.round(lo+(hi-lo)*j/ticks);
  svg+=`<path d="M${L},${y(v)}H${R}" stroke="var(--grid)"/><text x="${L-8}" y="${y(v)+4}" text-anchor="end">${v}</text>`;
 }
 const n=W<500?3:6;
 for(let j=0;j<=n;j++){
  const t=start+(end-start)*j/n;
  svg+=`<text x="${x(t)}" y="${H-6}" text-anchor="${j===0?'start':j===n?'end':'middle'}">${utc(t).slice(0,5)}</text>`;
 }
 for(const {data,c,i} of show){
  svg+=`<defs><linearGradient id="fill${i}" x1="0" x2="0" y1="0" y2="1"><stop stop-color="${c}" stop-opacity=".14"/><stop offset="1" stop-color="${c}" stop-opacity="0"/></linearGradient></defs>`;
  for(const line of segments(data)){
   const path=line.map(([t,v],j)=>j?'H'+x(t)+'V'+y(v):'M'+x(t)+','+y(v)).join('');
   const [t,v]=line.at(-1);
   if(skin['chart.area']==='true'&&line.length>1)svg+=`<path d="${path}V${B}H${x(line[0][0])}Z" fill="url(#fill${i})"/>`;
   svg+=`<path d="${path}" fill="none" stroke="${c}" stroke-width="${skin['chart.stroke']}" stroke-linejoin="round"/><circle cx="${x(t)}" cy="${y(v)}" r="3.5" fill="${c}" stroke="var(--panel)"/>`;
  }
 }
 box.innerHTML=svg+`<path id="cross" d="M0,${T}V${B}" visibility="hidden" stroke="var(--muted)" stroke-dasharray="3 3"/></svg><div class="tip" id="tip" hidden></div>`;
 const chart=box.querySelector('svg'),tip=$('tip');
 let cursor=end-60000;
 function inspect(t){
  cursor=Math.max(start,Math.min(end-60000,Math.round(t/60000)*60000));
  $('cross').setAttribute('visibility','visible');
  $('cross').setAttribute('transform','translate('+x(cursor)+',0)');
  tip.hidden=false;
  tip.innerHTML='<small>'+date(cursor)+' UTC</small>'+show.map(({data,m,c})=>{
   const value=data.find(p=>p[0]===cursor)?.[1];
   return `<div><i class="dot" style="color:${c}"></i> ${esc(label(m))} <b>${value==null?'—':Number(value.toFixed(1))+' '+esc(unit(m))}</b></div>`;
  }).join('');
  tip.style.left=Math.max(0,Math.min(W-tip.offsetWidth,x(cursor)+(x(cursor)>W/2?-tip.offsetWidth-10:10)))+'px';
 }
 chart.onpointermove=e=>inspect(start+((e.clientX-chart.getBoundingClientRect().left)-L)/(R-L)*(end-start));
 chart.onkeydown=e=>{
  if(['ArrowLeft','ArrowRight'].includes(e.key)){e.preventDefault();inspect(cursor+(e.key==='ArrowLeft'?-60000:60000))}
 };
 chart.onblur=chart.onpointerleave=()=>{tip.hidden=true;$('cross').setAttribute('visibility','hidden')};
}
function showDetails(i){
 const {ts,metric:m}=snapshot.latest[i];
 $('title').textContent=label(m);
 $('details').innerHTML=`<p>${esc(m.description||m.name)} · ${esc(ts)}</p>
  <code>${esc(m.oid)}</code><p>Raw value ${esc(m.value??'—')} ${esc(m.unit)}
  ${m.capacity!=null?' · Capacity '+esc(m.capacity):''}</p><p>Quality ${esc(m.quality)} ${m.status!=null?' · Status '+esc(m.status):''}</p>`;
 $('modal').showModal();
}
$('close').onclick=()=>$('modal').close();
$('query').oninput=list;
$('unit').onclick=()=>{fahrenheit=!fahrenheit;draw()};
$('refresh').onclick=()=>refresh();
$('export').onclick=()=>{
 const rows=[['device','timestamp_utc','oid','name','index','kind','value','unit','percent','quality','status','capacity']];
 for(const {ts,metric:m} of snapshot.history){
  rows.push([selected,ts,m.oid,m.name,m.index,m.kind,m.value,m.unit,m.percent,m.quality,m.status,m.capacity]);
 }
 const csv=rows.map(r=>r.map(v=>'"'+String(v??'').replaceAll('"','""')+'"').join(',')).join('\r\n');
 const a=document.createElement('a');
 a.href=URL.createObjectURL(new Blob([csv],{type:'text/csv'}));
 a.download=selected+'-'+minutes+'m.csv';a.click();setTimeout(()=>URL.revokeObjectURL(a.href),2000);
};
document.addEventListener('click',e=>{
 const d=e.target.closest('button')?.dataset;
 if(!d)return;
 if(d.skin!==undefined)selectDefault(+d.skin);
 if(d.device!==undefined){
  selected=devices[+d.device].id;
  focusOID='';
  snapshot=null;
  refresh();
 }
 if(d.range!==undefined){minutes=+d.range;snapshot=null;refresh()}
 if(d.focus!==undefined){
  const oid=snapshot.latest[+d.focus].metric.oid;
  focusOID=focusOID===oid?'':oid;
  draw();
 }
 if(d.details!==undefined)showDetails(+d.details);
});
function message(text,warn=false){
 $('message').textContent=text;
 $('message').hidden=!text;
 $('message').className='panel'+(warn?' warn':'');
}
async function refresh(){
 pending?.abort();
 const request=new AbortController();
 pending=request;
 const timer=setTimeout(()=>request.abort(),12000);
 const get=async path=>{
  const res=await fetch('/api/v1/devices'+path,{signal:request.signal,cache:'no-store'});
  if(!res.ok)throw Error('API unavailable');
  return res.json();
 };
 $('refresh').disabled=true;
 if(!snapshot){message('Reading devices…');draw()}
 try{
  const catalog=(await get('')).devices;
  if(request!==pending)return;
  devices=catalog;
  if(!devices.length){
   snapshot=null;failed=false;selected='';
   message('Waiting for the first measurement. Start the collector with make live.');
   return;
  }
  if(!devices.some(d=>d.id===selected)){
   selected=devices[0].id;focusOID='';snapshot=null;
  }
  const root='/'+encodeURIComponent(selected);
  const end=Math.floor(Date.now()/60000)*60000+60000,start=end-minutes*60000;
  const query=new URLSearchParams({from:new Date(start).toISOString(),to:new Date(end).toISOString()});
  const [last,history]=await Promise.all([get(root+'/latest'),get(root+'/history?'+query)]);
  if(request!==pending)return;
  if(!last.samples.length)throw Error('Empty snapshot');
  snapshot={latest:last.samples,history:history.samples,start,end,truncated:history.truncated};
  failed=false;
  message('');
 }catch{
  if(request!==pending)return;
  failed=true;
  message('Cannot read the API. '+(snapshot?'Showing the last successful readings. ':'')+'Retrying in 30 seconds.',true);
 }finally{
  clearTimeout(timer);
  if(request===pending){pending=null;$('refresh').disabled=false;draw()}
 }
}
readSettings();
paint(parseSkin(stored(applied)));
window.addEventListener('resize',plot);
refresh();
setInterval(()=>{if(!pending&&!document.hidden)refresh()},30000);
document.addEventListener('visibilitychange',()=>{if(!document.hidden&&!pending)refresh()});
