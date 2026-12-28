/* Potongan bersama mockup Kelir. Hanya untuk melihat rancangan, bukan kode produk. */
const Q=new URLSearchParams(location.search);
const ico=(n,c='')=>`<svg class="i ${c}" viewBox="0 0 24 24" aria-hidden="true">${ICONS[n]||''}</svg>`;
const ib=(n,l,c='')=>`<button class="ib ${c}" aria-label="${l}" title="${l}">${ico(n)}</button>`;
/* Bilah: siluet gunungan yang juga ujung pena, dari app/assets/brand/nalarupa-small.svg */
const NIB='M12 1.4C12.6 5 19.7 11 19.7 16.3c0 2-1 2.8-2.4 2.8H6.7c-1.4 0-2.4-.8-2.4-2.8C4.3 11 11.4 5 12 1.4Z';
const nib=(c='currentColor',cls='nib')=>`<svg class="${cls}" viewBox="3 0 18 24" aria-hidden="true"><path fill="${c}" fill-rule="evenodd" d="${NIB}M11.3 4.6v8.3a2 2 0 1 0 1.4 0V4.6a14 14 0 0 1-.7-1.4 14 14 0 0 1-.7 1.4Z"/><rect x="4.6" y="20.6" width="14.8" height="2.2" rx="1.1" fill="${c}"/></svg>`;
const kawung=(full)=>`<svg class="i ${full?'f':''}" viewBox="0 0 24 24" aria-hidden="true">${[45,135,225,315].map(a=>`<ellipse cx="12" cy="6.4" rx="2.9" ry="4.6" transform="rotate(${a} 12 12)"/>`).join('')}</svg>`;
const A={Candra:1,Wulan:2,Bayu:3,Sekar:4,Tirta:5,Langit:6};
const ac=(n,s='')=>`var(--a${A[n]}${s})`;
const pres=(n,txt)=>`<span class="pres" style="padding:0 4px">${nib(ac(n,'-lift'))}<span class="cut"><b class="m" style="color:var(--ink)">${n}</b>${txt?` <span class="i2">${txt}</span>`:''}</span></span>`;
const fld=(k,v,o={})=>`<div class="fld ${o.md?'hasmd':''} ${o.c||''}" role="textbox" aria-label="${o.l||k}" title="${o.l||k}">${k?`<span class="k">${k}</span>`:''}${o.pre||''}<span class="v ${/^-?\d/.test(v)&&!o.mono?'num':''} ${o.mono?'mono':''}">${v}</span>${o.u?`<span class="u">${o.u}</span>`:''}${o.md?`<button class="md ${String(v).replace(/<[^>]*>/g,'').length>5?'arr':''}" aria-label="${o.l||k}: ${o.md}" title="${o.l||k}: ${o.md}">${String(v).replace(/<[^>]*>/g,'').length>5?ico('chevron-down').replace('class="i "','class="i" style="width:12px;height:12px;margin:6px auto"'):o.md}</button>`:''}${o.wait?ico('clock'):''}</div>`;
const btn=(t,c='',i='')=>`<button class="btn ${c}">${i?ico(i):''}${t}</button>`;

/* ---------- karya contoh di kanvas: materi milik Nalarupa ---------- */
const F="font-family='Inter,Segoe UI,sans-serif'";
const kaw=(id,c)=>`<pattern id="${id}" width="96" height="96" patternUnits="userSpaceOnUse">${[45,135,225,315].map(a=>`<ellipse cx="48" cy="22" rx="13" ry="21" fill="none" stroke="${c}" stroke-width="3" transform="rotate(${a} 48 48)"/><ellipse cx="48" cy="28" rx="3" ry="8" fill="${c}" transform="rotate(${a} 48 48)"/>`).join('')}<circle cx="48" cy="48" r="4" fill="${c}"/></pattern>`;
const ART={
 landing:(o={})=>`<svg viewBox="0 0 1200 760" xmlns="http://www.w3.org/2000/svg"><defs>${kaw('k1','#F2B632')}<clipPath id="ar"><path d="M720 760V330a190 190 0 0 1 380 0V760Z"/></clipPath></defs>
  <rect width="1200" height="760" fill="#0F3D2E"/><g ${F} fill="#FFF8E7">
  <text x="72" y="72" font-size="24" font-weight="700">Pagi Kawung</text><g font-size="17" fill="#CFE0D2"><text x="640" y="72">Menu</text><text x="724" y="72">Kebun</text><text x="816" y="72">Lokasi</text></g>
  <rect x="966" y="42" width="162" height="48" rx="6" fill="#F2B632"/><text x="1047" y="72" font-size="17" font-weight="600" fill="#1C1503" text-anchor="middle">Pesan meja</text>
  <g font-size="82" font-weight="750" letter-spacing="-2.4"><text x="72" y="266">${o.t1||'Sarapan'}</text><text x="72" y="352">${o.t2||'sebelum pasar'}</text><text x="72" y="438">${o.t3||'bangun.'}</text></g>
  <g font-size="21" fill="#CFE0D2"><text x="72" y="502">Nasi liwet, bubur gurih, dan kopi tubruk dari</text><text x="72" y="532">dapur yang menyala sejak pukul empat.</text></g>
  <g transform="translate(0 ${o.dy||0})" opacity="${o.fade||1}"><rect x="72" y="584" width="212" height="60" rx="6" fill="#FFF8E7"/><text x="178" y="621" font-size="19" font-weight="600" fill="#0F3D2E" text-anchor="middle">Lihat menu hari ini</text></g>
  <text x="312" y="621" font-size="19" fill="#FFF8E7">Buka 04.00–10.00</text></g>
  <g clip-path="url(#ar)"><rect x="720" y="140" width="380" height="620" fill="#0A2C21"/><rect x="720" y="140" width="380" height="620" fill="url(#k1)"/></g><circle cx="910" cy="420" r="92" fill="#F2B632"/><circle cx="910" cy="420" r="66" fill="#6B3A12"/><path d="M880 396c18-14 44-12 56 4" stroke="#A8672B" stroke-width="6" fill="none" stroke-linecap="round"/></svg>`,
 menu:()=>`<svg viewBox="0 0 390 760" xmlns="http://www.w3.org/2000/svg"><rect width="390" height="760" fill="#FFF8E7"/><g ${F} fill="#0F3D2E"><text x="24" y="60" font-size="20" font-weight="700">Pagi Kawung</text><text x="24" y="126" font-size="38" font-weight="750" letter-spacing="-1">Menu hari ini</text>
  ${[['Nasi liwet Solo','28.000','#F2B632'],['Bubur gurih','18.000','#C9562B'],['Jenang sumsum','15.000','#E9D9B0'],['Kopi tubruk','12.000','#6B3A12']].map(([n,p,c],i)=>`<g transform="translate(24 ${160+i*122})"><rect width="342" height="106" rx="8" fill="#fff" stroke="#E7DCC2"/><circle cx="54" cy="53" r="32" fill="${c}"/><text x="104" y="48" font-size="19" font-weight="650">${n}</text><text x="104" y="76" font-size="17" fill="#5C6B5F">Rp ${p}</text><rect x="290" y="35" width="36" height="36" rx="6" fill="#0F3D2E"/><path d="M308 45v16M300 53h16" stroke="#FFF8E7" stroke-width="2.5"/></g>`).join('')}
  <rect x="24" y="668" width="342" height="60" rx="8" fill="#0F3D2E"/><text x="195" y="705" font-size="18" font-weight="600" fill="#FFF8E7" text-anchor="middle">Pesan 2 menu · Rp 46.000</text></g></svg>`,
 reserve:(n=9)=>`<svg viewBox="0 0 1200 560" xmlns="http://www.w3.org/2000/svg"><rect width="1200" height="560" fill="#F2B632"/><g ${F} fill="#1C1503">
  ${n>0?`<text x="72" y="72" font-size="24" font-weight="700">Pagi Kawung</text>`:''}${n>1?`<g font-size="66" font-weight="750" letter-spacing="-1.8"><text x="72" y="236">Meja Anda,</text><text x="72" y="306">jam berapa?</text></g>`:''}
  ${n>2?`<g font-size="20"><text x="72" y="364">Kami simpan meja selama 15 menit.</text><text x="72" y="392">Setelah itu, giliran tamu berikutnya.</text></g>`:''}
  ${n>3?`<rect x="660" y="88" width="468" height="400" rx="10" fill="#FFF8E7"/>`:''}${n>4?`<text x="692" y="140" font-size="17" font-weight="600">Tanggal</text><rect x="692" y="154" width="404" height="52" rx="6" fill="#fff" stroke="#CDBf98"/><text x="710" y="187" font-size="18">Sabtu, 2 Januari</text>`:''}
  ${n>5?`<text x="692" y="244" font-size="17" font-weight="600">Jam</text>${['04.30','05.30','06.30','07.30'].map((t,i)=>`<rect x="${692+i*103}" y="258" width="95" height="48" rx="6" fill="${i==1?'#0F3D2E':'#fff'}" stroke="#CDBF98"/><text x="${739.5+i*103}" y="289" font-size="18" text-anchor="middle" fill="${i==1?'#FFF8E7':'#1C1503'}">${t}</text>`).join('')}`:''}
  ${n>6?`<text x="692" y="346" font-size="17" font-weight="600">Tamu</text><rect x="692" y="360" width="196" height="48" rx="6" fill="#fff" stroke="#CDBF98"/><text x="710" y="391" font-size="18">4 orang</text>`:''}${n>7?`<rect x="908" y="360" width="188" height="48" rx="6" fill="#0F3D2E"/><text x="1002" y="391" font-size="18" font-weight="600" fill="#FFF8E7" text-anchor="middle">Simpan meja</text>`:''}</g></svg>`};
const W={landing:[0,0,1200,760],menu:[1290,0,390,760],reserve:[0,900,1200,560]};

function stage(cam,items,over='',extra=''){
  const {z,x,y}=cam, px=(v)=>Math.round(v*10)/10;
  const R=(a)=>`left:${px(x+a[0]*z)}px;top:${px(y+a[1]*z)}px;width:${px(a[2]*z)}px;height:${px(a[3]*z)}px`;
  const boards=items.map(it=>`<div class="ab ${it.edge?'edge':''}" style="${R(W[it.k])}">${it.nolabel?'':`<div class="nm" style="${it.nmc?`color:${it.nmc}`:''}">${it.name}</div>`}${it.art}</div>`).join('');
  const ctx={R,z,x,y,at:(a)=>[px(x+a[0]*z),px(y+a[1]*z)]};
  return `<div class="stage" role="group" aria-label="Canvas">${boards}${typeof over==='function'?over(ctx):over}${extra}</div>`;
}
/* Handle tengah hilang bila sisi di layar di bawah 40 px, supaya isi kecil tetap terbaca */
const sel=(c,a,o={})=>`<div class="selbox" style="${c.R(a)};box-shadow:0 0 0 2.5px rgb(255 255 255/.75)">${o.h===0?'':['0 0','100% 0','100% 100%','0 100%',...(a[2]*c.z>40&&a[3]*c.z>40?['50% 0','100% 50%','50% 100%','0 50%']:[])].map(p=>{const[l,t]=p.split(' ');return`<i style="left:${l};top:${t}"></i>`}).join('')}</div>${o.badge?`<div class="badge" style="left:${c.x+(a[0]+a[2]/2)*c.z}px;top:${c.y+(a[1]+a[3])*c.z+8}px;transform:translateX(-50%)">${o.badge}</div>`:''}`;
let STAGE=[1e4,1e4],SHORT=false; /* SHORT: tinggi jendela di bawah 600 */
const cur=(c,p,n,t='')=>{const[l,y]=c.at(p),wl=(n+t).length*7.2+22,fx=l+16+wl>STAGE[0]-8,fy=y+44>STAGE[1]-8;return`<svg class="nibcur" style="left:${l-10}px;top:${y-2}px;transform-origin:50% 6%;transform:rotate(-38deg)" viewBox="3 0 18 24"><path d="${NIB}" fill="${ac(n)}" stroke="#fff" stroke-width="1.6"/><path d="M12 4.4v9" stroke="#fff" stroke-width="1.1"/><circle cx="12" cy="14.4" r="1.5" fill="#fff"/></svg><div class="plate" style="--c:${ac(n)};${fx?`left:${l-wl-2}px`:`left:${l+16}px`};top:${fy?y-26:y+17}px">${n}${t?` <span style="font-weight:400">${t}</span>`:''}</div>`};

/* Agen yang diam (berpikir, menunggu, butuh Anda) menepi ke baris judul frame, tidak pernah di atas karya */
const park=(c,frame,list)=>{const f=W[frame];return`<div style="position:absolute;right:${STAGE[0]-(c.x+(f[0]+f[2])*c.z)}px;top:${c.y+f[1]*c.z-25}px;display:flex;gap:4px">${list.map(([n,t])=>`<span class="plate row" style="--c:${ac(n)};position:static;gap:5px;padding:0 7px 0 5px"><svg viewBox="3 0 18 24" style="width:9px;height:12px"><path d="${NIB}" fill="#fff"/></svg>${n}${t?` <span style="font-weight:400">${t}</span>`:''}</span>`).join('')}</div>`};

/* ---------- rangka editor ---------- */
const TOOLS=[['mouse-pointer-2','Move (V)'],['frame','Frame (F)'],['square','Rectangle (R)'],['circle','Ellipse (O)'],['type','Text (T)'],['pen-tool','Pen (P)'],['hand','Hand (H)']];
/* Status simpan: [kata, jenis]. dirty dan partial bertitik jingga, bad merah, selain itu tenang */
const STAT={dirty:['var(--ink-2)','var(--act)'],partial:['var(--ink-2)','var(--act)'],bad:['var(--danger)','var(--danger)'],ok:['var(--ink-3)',''],lock:['var(--ink-2)','']};
function topbar(o={}){
  const [w,k]=o.save||['Unsaved changes','dirty'],[c,d]=STAT[k];
  return `<div class="top" role="toolbar" aria-label="Document and tools"><div class="id">${ib('house','Home')}
  <button aria-label="${o.title||'Pagi Kawung'}, ${w}. Document menu" title="${o.title||'Pagi Kawung'}"><span class="row" style="gap:4px;min-width:0;max-width:100%"><span class="b cut">${o.title||'Pagi Kawung'}</span>${ico('chevron-down')}</span><span class="row t12 num" style="gap:6px;min-width:0;max-width:100%;color:${c}">${d?`<i style="width:6px;height:6px;border-radius:50%;background:${d};flex:none"></i>`:k=='lock'?ico('lock').replace('class="i "','class="i" style="width:12px;height:12px"'):''}<span class="cut">${w}</span></span></button></div>
  ${TOOLS.map(([i,l],n)=>ib(i,l,(o.tool||0)==n?'on':(o.ro&&n>0&&n<6?'off':''))).join('')}<span class="sep"></span>${ib('undo-2',o.undo||'Undo (Ctrl+Z)',o.ro?'off':'')}${ib('redo-2','Redo (Ctrl+Shift+Z)','off')}
  <span class="grow"></span>${btn('Present','quiet','play')}${btn('Export','quiet','download')}<span style="width:4px"></span>${o.ro?btn('Save a copy…','','save'):btn('Save','','save')}</div>`}
/* Kiri: yang sedang berjalan, dimulai dari Stop di tempat yang tidak pernah bergeser. Kanan: di mana Anda melihat */
function foot(o={}){
  return `<div class="foot" role="group" aria-label="Status">${ib('dockl','Hide left panel (Ctrl+\\)')}${o.agents?`${o.agents[0]}<span class="run">${o.agents[1]}</span>${o.agents[2]||''}`:''}${o.held?`<span class="sep"></span><button class="ctx" style="color:var(--you-lift);flex:none">${ico('clock')}${o.held}</button>`:''}${o.task?`<span class="sep"></span>${o.task}`:''}
  <span class="grow" style="min-width:8px"></span><button class="ctx" aria-label="Pages" title="${o.page||'Site'}" style="max-width:${o.pw||200}px">${ico('page')}<span class="cut">${o.page||'Site'}</span><span class="i3 num" style="flex:none">${o.pn||'1/3'}</span>${ico('chevron-down')}</button><span class="sep"></span>${ib('minus','Zoom out (-)')}<button class="ctx num" style="min-width:52px;justify-content:center" aria-label="Zoom">${o.zoom||'47%'}</button>${ib('plus','Zoom in (+)')}${ib('fit','Fit all (Shift+1)')}${ib('dockr','Hide right panel (Ctrl+Alt+\\)')}</div>`}
/* Isi bagian agen: tombol Stop, keterangan, lalu aksi bila ada */
const run=(n,txt,act='')=>[stopBtn(),pres(n,txt),act];
const dockTabs=(on,l=['Agent','Layers','Slides'],dot)=>`<div class="tabs" role="tablist">${l.map(t=>`<button role="tab" class="${t==on?'on':''}">${t}${dot&&t=='Agent'&&t!=on?nib(dot):''}</button>`).join('')}${on=='Agent'?`<span class="grow"></span><span class="row">${ib('history','Earlier chats')}${ib('plus','New chat')}</span>`:''}</div>`;

/* ---------- Layers dan Pages ---------- */
/* Halaman paling banyak lima baris lalu menggulir. Lekukan mengikuti aplikasi sekarang: 14 sampai tingkat 6, lalu 3, paling jauh 120 */
const indent=d=>Math.min(Math.min(d,6)*14+Math.max(d-6,0)*3,120);
function layers(o={}){
  const P=o.pages||[['Site',1],['Checkout',0,o.pageAgent],['Components',0]];
  const mp=SHORT?84:140;
  const L=o.rows||[[0,'v','frame','Reservation'],[0,'^','frame','Landing'],[1,'v','frame','Nav'],[1,'^','frame','Hero'],[2,'','type','Headline'],[2,'','type','Lead'],[2,'^','frame','Actions'],[3,'v','ci','Button / Primary','sel'],[3,'','type','Hours'],[1,'','frame','Arch'],[0,'v','frame','Menu']];
  return `<div class="col" style="min-height:0;flex:1"><div class="row" style="height:32px;padding:0 4px 0 12px;flex:none"><span class="b grow">Pages${P.length>5?` <span class="i3 num" style="font-weight:400">${P.length}</span>`:''}</span>${ib('plus','Add page')}</div>
  <div role="list" aria-label="Pages" class="scr" style="max-height:${mp}px;flex:none">${P.map(p=>`<div class="li" role="listitem" ${p[1]?'aria-current="page"':''} style="padding-left:12px;${p[1]?'color:var(--ink);background:var(--raised)':''}">${ico('page')}<span class="grow cut ${p[1]?'m':''}">${p[0]}</span>${p[2]?`<span class="pres t12">${nib(ac(p[2],'-lift'))}<span class="i2">${p[2]}</span></span>`:''}${p[1]?ico('check'):''}</div>`).join('')}</div>
  <div class="row" style="height:32px;padding:0 4px 0 12px;margin-top:8px;border-top:1px solid var(--line);flex:none"><span class="b grow">Layers</span></div>
  <div role="tree" aria-label="Layers" class="grow scr">${L.map(([d,c,i,n,s,x])=>`<div class="li ${s=='sel'?'sel':s||''}" role="treeitem" aria-level="${d+1}" style="padding-left:${6+indent(d)}px">${c?ico(c=='v'?'chevron-right':'chevron-down'):'<span style="width:14px;flex:none"></span>'}${i=='cm'?kawung(1):i=='ci'?kawung(0):ico(i)}<span class="grow cut">${n}</span>${x||''}</div>`).join('')}</div></div>`}

/* ---------- Inspector ---------- */
const apad=`<div role="group" aria-label="Alignment" style="display:grid;grid-template-columns:repeat(3,1fr);background:var(--well);border-radius:5px;width:84px;height:100px;padding:4px;flex:none">${[...Array(9)].map((_,i)=>`<span style="display:grid;place-items:center">${i==3?`<i style="width:12px;height:3px;border-radius:2px;background:var(--you-lift);box-shadow:0 5px 0 var(--you-lift)"></i>`:`<i style="width:3px;height:3px;border-radius:2px;background:var(--ink-3)"></i>`}</span>`).join('')}</div>`;
const secText=(o={})=>`<div class="sec"><div class="h"><span class="grow">Text</span></div>${o.c===0?'':`<div class="fld area" role="textbox" aria-multiline="true" aria-label="Text content">${o.c||'Nasi liwet, bubur gurih, dan kopi tubruk dari dapur yang menyala sejak pukul empat.'}</div>`}${fld('',o.f||'Inter',{l:'Font family'})}<div class="g2">${fld('S',o.s||'21',{l:'Font size'})}${fld('',o.wt||'Regular',{l:'Font weight'})}${fld('L',o.lh||'30',{l:'Line height'})}${fld('K',o.k||'0',{l:'Letter spacing'})}</div><div class="seg"><button class="on" aria-label="Align text left">${ico('textl')}</button><button aria-label="Center text">${ico('textc')}</button><button aria-label="Align text right">${ico('textr')}</button></div></div>`;
/* Urutan seksi menurut seringnya dipakai. Instance menaruh komponennya paling atas, karena itu alasan ia dipilih */
function inspector(o={}){
  const w=o.wait||{},ins=!o.text&&!o.icon;
  return `<div class="col grow scr" role="group" aria-label="Design">
  <div class="sec" style="padding-top:8px"><div class="row" style="gap:8px">${o.icon||kawung(0)}${fld('',o.name||'Button / Primary',{l:'Layer name'})}${ib('eye','Hide layer')}</div>
   ${ins?`<div class="row" style="gap:4px;margin-left:-6px"><button class="ctx t12 grow" title="List what differs from the main component" style="justify-content:flex-start"><span class="cut">1 change</span>${ico('chevron-down')}</button>${btn('Go to main','sm')}</div>`:''}
   <div class="row" style="justify-content:space-between;margin:0 -4px">${[['al','Align left (Alt+A)'],['ach','Align centers (Alt+H)'],['ar','Align right (Alt+D)'],['at','Align top (Alt+W)'],['acv','Align middles (Alt+V)'],['ab','Align bottom (Alt+S)']].map(x=>ib(...x)).join('')}</div></div>
  <div class="sec"><div class="g2">${fld('X',o.x||'72',{l:'X position',c:w.x?'wait':'',wait:w.x})}${fld('Y',o.y||'584',{l:'Y position',c:w.y?'wait':'',wait:w.y})}${fld('W',o.w||'212',{l:'Width',md:o.wm||'Fixed',c:w.w?'wait':''})}${fld('H',o.h||'60',{l:'Height',md:o.hm||'Hug'})}</div><div class="g3">${fld(ico('rot'),'0°',{l:'Rotation'})}${fld(ico('rad'),o.rad||'6',{l:'Corner radius'})}${fld(ico('opac'),'100%',{l:'Opacity'})}</div></div>
  ${o.text?secText(o.text):`<div class="sec"><div class="h"><span class="grow">Layout</span>${ib('x','Remove auto layout (Alt+Shift+A)')}</div><div class="seg" role="radiogroup" aria-label="Direction"><button aria-label="Free">${ico('free')}</button><button class="on" aria-label="Row">${ico('row')}</button><button aria-label="Column">${ico('colm')}</button></div>
   <div class="row" style="gap:8px;align-items:stretch">${apad}<div class="col grow" style="gap:8px">${fld('G','12',{l:'Gap',md:'Packed'})}${fld('P','18, 24',{l:'Padding'})}<button class="row" role="switch" aria-checked="false" style="gap:8px;height:28px"><span class="grow i2">Clip</span><span style="width:32px;height:18px;border-radius:9px;background:var(--well);box-shadow:inset 0 0 0 1px var(--line-strong);position:relative"><i style="position:absolute;left:3px;top:3px;width:12px;height:12px;border-radius:50%;background:var(--ink-3)"></i></span></button></div></div></div>`}
  <div class="sec"><div class="h"><span class="grow">Fill</span>${ib('plus','Add fill')}</div><div class="row" style="gap:8px">${fld('',o.fill||'FFF8E7',{l:'Fill color',pre:`<i class="sw" style="background:#${o.fill||'FFF8E7'}"></i>`,mono:1,u:'100%'})}${ib('eye','Hide fill')}</div></div>
  <div class="sec"><div class="h"><span class="grow">Stroke</span>${ib('plus','Add stroke')}</div></div>
  <div class="sec"><div class="h"><span class="grow">Effects</span>${ib('plus','Add effect')}</div>${o.fx===0?'':`<div class="row" style="gap:8px">${fld('','Drop shadow',{l:'Effect',u:'12'})}${ib('eye','Hide effect')}</div>`}</div>
  <div class="sec" style="border:0"><div class="h"><span class="grow">Export</span>${ib('plus','Add export')}</div></div></div>`}
/* Menu: nama di kiri, pintasan di kanan, garis di antara kelompok */
const menu=(items,st)=>`<div class="pop scr" role="menu" style="${st}">${items.map((i,n)=>i=='-'?'<hr>':`<button class="mi ${i[2]||''}" role="menuitem" style="width:100%">${i[0]}<span class="kbd">${i[1]||''}</span></button>`).join('')}</div>`;
const nothing=`<div class="col grow" style="padding:12px;gap:6px"><span class="b">Nothing selected</span><span class="i2">Click a layer to change it here. Drag on the canvas to select several.</span></div>`;

/* ---------- Agen ---------- */
const brief=(t,att)=>`<div style="background:var(--raised);border-radius:8px;padding:10px 12px" class="t14">${t}${att?`<div class="row" style="gap:6px;margin-top:8px">${att}</div>`:''}</div>`;
const chip=(i,t)=>`<span class="tag row" style="gap:5px;height:22px;background:var(--well)">${i}${t}</span>`;
const say=(n,t,m='')=>`<div class="col" style="gap:4px"><div class="row" style="gap:6px"><b class="m" style="color:${ac(n,'-lift')}">${n}</b><span class="i3 t12">${m}</span></div>${t?`<div class="t14" style="color:var(--ink)">${t}</div>`:''}</div>`;
const step=(i,t,r='',c='')=>`<div class="row" style="gap:8px;min-height:24px;color:var(--ink-2);${c}">${i}<span class="grow cut">${t}</span><span class="i3 t12 num">${r}</span></div>`;
/* Baris konteks menyebut persis yang dibaca agen: halaman, lalu seleksi. Meter memori baru tampil mulai 60% */
function composer(o={}){
  const m=+(o.ctx||18);
  return `<div style="padding:8px 12px 12px;border-top:1px solid var(--line);flex:none">${o.above||''}<div style="background:var(--well);border-radius:8px;position:relative;padding:8px 8px 6px 10px" class="${o.focus?'focus':''}">
  ${o.off||(o.on===0&&!o.sel&&!o.chips&&m<60)?'':`<div class="row" style="gap:6px;margin-bottom:6px;flex-wrap:wrap">${o.on===0?'':`<span class="tag row" style="gap:5px;height:22px;background:var(--hover)">${ico('page')}On ${o.on||'Site'}</span>`}${o.sel?`<span class="tag row" style="gap:5px;height:22px;background:var(--hover)">${ico('target')}${o.sel}</span>`:''}${o.chips||''}${m>=60?`<span class="grow"></span><button class="ctx t12 num" title="How much of the conversation the model can still hold" style="${m>=85?'color:var(--warn)':''}">Memory ${m}%</button>`:''}</div>`}
  <div class="t14 ${o.text?'':'i3'}" style="min-height:21px">${o.text||o.ph||'Describe a design or a change'}</div>
  <div class="row" style="gap:2px;margin-top:4px;margin-left:-6px">${ib('clip','Attach layers, images or a web page (Ctrl+L)')}<button class="ctx grow" style="justify-content:flex-start" title="Setup for the next message"><span class="cut">${o.setup||'Sonnet 5.6'}</span>${ico('chevron-down')}</button>
   <button class="ib" aria-label="${o.running?'Send after this turn':'Send'}" style="background:${o.text?'var(--act)':'var(--raised)'};color:${o.text?'var(--act-ink)':'var(--ink-off)'}">${ico('up')}</button></div></div></div>`}
const stopBtn=(l='Stop')=>`<button class="btn sm stop" title="${l} (Ctrl+.)" style="min-width:80px">${ico('stop')}${l}</button>`;
/* Kepala panel hanya ada bila agen lebih dari satu. Stop tetap satu, di baris status */
const runHead=(rows,more)=>`<div role="list" aria-label="Agents" style="padding:4px 0;border-bottom:1px solid var(--line);flex:none">${rows.map(r=>`<button class="li" title="Show ${r[0]} on the canvas" style="width:100%;padding:0 12px;gap:8px">${nib(ac(r[0],'-lift'))}<b class="m" style="color:var(--ink);flex:none">${r[0]}</b><span class="grow cut">${r[1]}</span><span class="i3 t12 num" style="flex:none">${r[2]||''}</span></button>`).join('')}${more?`<button class="li i3" style="width:100%;padding:0 12px 0 36px">${more}</button>`:''}</div>`;
const agentPane=(o)=>`${o.head||''}<div class="grow" style="min-height:0;overflow:hidden;display:flex;flex-direction:column-reverse"><div class="col" style="padding:12px;gap:14px;margin-bottom:auto">${o.body}</div></div>${o.ask?`<div style="padding:0 12px 8px;flex:none">${o.ask}</div>`:''}${o.ask&&SHORT?'':composer(o.comp||{})}`;
const result=(o)=>`<div style="border-radius:8px;background:var(--raised);padding:10px 12px" class="col up"><div class="row" style="gap:8px"><span class="b grow">${o.t}</span><span class="i3 t12 num">${o.r||''}</span></div><div class="i2" style="margin:2px 0 8px">${o.d}</div>${o.x||''}<div class="row" style="gap:4px;margin:0 -4px;flex-wrap:wrap">${o.a}</div></div>`;
function app(w,h,parts){return `<div class="app" style="width:${w}px;height:${h}px">${parts}</div>`}

const dialog=(o)=>`<div class="scrim"><div class="dlg" role="dialog" aria-label="${o.t}" style="width:${o.w||480}px"><div class="hd t16 b">${o.t}</div><div class="bd col" style="gap:14px">${o.b}</div><div class="ft">${o.f}</div></div></div>`;
const lossRow=(i,t,n,a)=>`<div class="row" style="min-height:48px;gap:10px;border-top:1px solid var(--line)">${ico(i)}<span class="col grow"><span>${t}</span><span class="i3 t12">${a}</span></span><span class="i2 num">${n}</span></div>`;
const note=(i,c,t,d,a='',x=1)=>`<div class="note" role="${c?'alert':'status'}"><span style="color:${c||'var(--ink-2)'};padding-top:1px">${ico(i)}</span><span class="col grow" style="gap:2px"><span class="m">${t}</span>${d?`<span class="i2">${d}</span>`:''}${a?`<span class="row" style="gap:4px;margin:4px 0 0 -8px">${a}</span>`:''}</span>${x?ib('x','Close message'):''}</div>`;

/* Agen bekerja di luar pandangan: bilah menempel di tepi dan menunjuk ke arahnya */
const edge=(n,t,dir='down')=>`<button class="plate row" style="--c:${ac(n)};height:26px;padding:0 10px 0 8px;gap:6px;border-radius:5px;left:50%;transform:translateX(-50%);${dir=='down'?'bottom':'top'}:12px;box-shadow:0 0 0 1.5px #fff,0 4px 12px rgb(0 0 0/.24)"><svg viewBox="3 0 18 24" style="width:12px;height:16px;transform:rotate(${dir=='down'?180:0}deg)"><path d="${NIB}" fill="#fff"/></svg>${n} <span style="font-weight:400">${t}</span></button>`;

/* Tanda "lihat perubahan" milik agen selalu membawa bilah kecil di sudutnya, supaya pemiliknya terbaca tanpa warna */
const amark=(c,a,n)=>`<div class="mark" style="${c.R(a)};--c:${ac(n)}"><span style="position:absolute;right:calc(100% + 1.5px);top:-1.5px;width:14px;height:16px;background:${ac(n)};border-radius:3px 0 0 3px;display:grid;place-items:center"><svg viewBox="3 0 18 24" style="width:8px;height:11px"><path d="${NIB}" fill="#fff"/></svg></span></div>`;
