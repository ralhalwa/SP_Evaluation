import {todayInBahrain,statusFor} from './piscine.mjs'
import React,{useState as state,useEffect} from 'react'
import {createRoot} from 'react-dom/client'
import {Check,RotateCcw,CalendarArrowUp,ArrowUpRight,RefreshCw,Download,ChevronRight,X,Search,SlidersHorizontal,CalendarDays,Database,ArrowLeft} from 'lucide-react'
import './style.css'
const date=s=>s?new Date(s).toLocaleDateString('en-GB',{timeZone:'Asia/Bahrain',day:'numeric',month:'short',year:'numeric'}):'—'
const grades=['Pass','Fail','Retest','Next year'], cps=['cp1','cp2','cp3'], limits=[5,7,12]
function Avatar({p,id,large=false}){
 const [failed,setFailed]=state(false)
 const names=(p.name||p.login).trim().split(/\s+/)
 const initials=(names[0][0]+(names.length>1?names.at(-1)[0]:'')).toUpperCase()
 return <span className={'avatar'+(large?' large':'')} aria-hidden="true">
 {p.hasPhoto&&!failed?<img loading="lazy" alt="" src={'/api/piscines/'+id+'/participants/'+encodeURIComponent(p.login)+'/photo'} onError={()=>setFailed(true)}/>:initials}
 </span>
}
function Scores({p}){return <div className="scores">{cps.map((k,i)=><b key={k}>{p[k]}/{limits[i]}</b>)}</div>}
async function api(path,body){
let r=await fetch('/api/piscines'+path,body?{method:'PUT',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)}:{})
if(r.status===401){window.dispatchEvent(new Event("signedout"));throw Error("Please sign in again.")}
if(!r.ok)throw Error(r.status===409?'Another reviewer made changes. Refresh before saving.':'Could not load or save data. Check access and retry.')
let data=await r.json();if(data.setup&&path.startsWith('/'))throw Error('Server configuration changed. Reload the page.');return data
}
import Settings from "./Settings"
function Login(){
const [busy,wait]=state(false),[error,fail]=state('')
async function submit(e){
 e.preventDefault();wait(true);fail('')
 const form=e.currentTarget
 try{
 const response=await fetch('/api/session',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({username:form.username.value.trim(),password:form.password.value})})
 form.password.value=''
 if(response.ok){location.reload();return}
 fail(response.status===403?'Your Reboot01 account needs the admin role.':response.status===401?'Check your Reboot01 username and password.':'Could not reach Reboot01. Please try again.')
 }catch{fail('Connection failed. Please try again.')}finally{wait(false)}
}
return <main style={{maxWidth:460,margin:'8vh auto'}}><article style={{padding:36}}><nav><strong><i/>reboot<span>01</span></strong></nav><small>PISCINE REVIEWS</small><h2>Sign in with Reboot01</h2><p>Use your school admin account.</p><form style={{marginTop:24}} onSubmit={submit}><label htmlFor="username">Username</label><input required id="username" name="username" autoComplete="username"/><label htmlFor="password">Password</label><input required type="password" name="password" id="password" autoComplete="current-password"/>{error&&<p role="alert">{error}</p>}<button className="primary" disabled={busy}>{busy?'Checking access…':'Sign in'}</button></form></article></main>
}
function App(){
const [filter,setFilter]=state('All'),[today,setToday]=state(todayInBahrain)
useEffect(()=>{
 const sync=()=>setToday(todayInBahrain())
 const timer=setInterval(sync,10000)
 window.addEventListener('focus',sync)
 return ()=>{clearInterval(timer);window.removeEventListener('focus',sync)}
},[])
let [out,signout]=state(false)
useEffect(()=>{const end=()=>signout(true);window.addEventListener('signedout',end);return ()=>window.removeEventListener('signedout',end)},[])

let [data,set]=state(null),[id,choose]=state(null),[rows,update]=state([]),[busy,wait]=state(false),[error,fail]=state(''),[rules,toggle]=state(false)
async function load(next,refresh=false){
wait(true);fail('');try{let d=await api((next?'/'+next+'/participants':'')+(refresh?'?refresh=1':''));if(next)update(d);else set({...d,events:d.events.map((e,i)=>({...e,number:d.events.length-i}))});choose(next)}catch(e){fail(e.message)}finally{wait(false)}}
useEffect(()=>{load(null)},[])
if(out)return <Login/>
const events=(data?.events||[]).map(e=>({...e,status:statusFor(e.endAt,today)}))
const event=events.find(e=>e.id===id)
const visible=events.filter(e=>filter==='All'||e.status===filter)
const badge=e=><b className={'period '+e.status}>{e.status}</b>
return <><header><nav><strong><i/>reboot<span>01</span></strong><button className="tab" onClick={()=>choose(null)}>Piscines</button><button onClick={()=>toggle(!rules)}><SlidersHorizontal/> Settings</button><button onClick={async()=>{let r=await fetch('/api/session',{method:'DELETE',headers:{'Content-Type':'application/json'}});if(r.ok)location.reload()}}>Sign out</button></nav></header>
<main>{event&&<button onClick={()=>choose(null)}><ArrowLeft/> All Piscines</button>}
<div className="flex"><div><small>REBOOT 01  /  ADMISSIONS</small><h1>{event?'Piscine #'+event.number:'Piscines'}</h1>{event?<p>{date(event.startAt)} – {date(event.endAt)} {badge(event)}</p>:<p>Choose a Piscine to review participants and record decisions.</p>}</div>
<button className="white" disabled={busy} onClick={()=>load(id,true)}><RefreshCw/> Refresh</button></div>
{error&&<p role="alert">{error}</p>}
{!event&&data&&<div className="periods" role="group" aria-label="Piscine status">
{['All','Active','Inactive'].map(k=><button key={k} aria-pressed={filter===k} onClick={()=>setFilter(k)}>{k} <span>{k==='All'?events.length:events.filter(e=>e.status===k).length}</span></button>)}
</div>}
{busy?<article>Loading Piscines…</article>:event?<Directory key={id} {...{rows,update,id,number:event.number,admin:data.admin}}/>:<div className="grid">{visible.map(e=><article className="event" key={e.id} onClick={()=>load(e.id)}><div className="eventTop"><CalendarDays/>{badge(e)}</div><h2>Piscine #{e.number}</h2><p>{date(e.startAt)} – {date(e.endAt)}</p><button>Review participants <ArrowUpRight/></button></article>)}{data&&visible.length===0&&'No Piscines match this filter.'}</div>}
{rules&&<Settings api={api} close={()=>toggle(false)} saved={()=>{toggle(false);load(id,true)}}/>}</main></>}
const decisionIcons=[Check,X,RotateCcw,CalendarArrowUp]
function Decisions({p,id,update}){
 const [saving,wait]=state(false),[error,fail]=state('')
 async function pick(label){
  wait(true);fail('')
  try{
   const Decision=p.review.Decision===label?'':label
   const saved=await api('/'+id+'/participants/'+encodeURIComponent(p.login),{...p.review,Decision})
   update(current=>current.map(row=>row.login===saved.login?saved:row))
  }catch(e){fail(e.message)}finally{wait(false)}
 }
 return <div onClick={e=>e.stopPropagation()}>
 <div className="choices" role="group" aria-label={'Decision for '+p.login} aria-busy={saving}>
 {grades.map((label,i)=>{
 const Icon=decisionIcons[i],selected=p.review.Decision===label
 return <button key={label} type="button" disabled={saving} aria-label={label} data-tooltip={selected?label+' · Click to clear':label} aria-pressed={selected} onClick={()=>pick(label)}><Icon/></button>
 })}
 </div>
 {error&&<div role="alert" style={{whiteSpace:'normal',maxWidth:160}}>{error}</div>}
 </div>
}
function Directory({rows,update,id,number,admin}){
let [q,search]=state(''),[filters,set]=state({}),[sort,order]=state(['xp',-1]),[page,go]=state(0),[person,open]=state(null)
const [picked,select]=state([]),[menu,show]=state(null),[saving,setSaving]=state(false),[notice,notify]=state('')
useEffect(()=>{select([]);show(null);notify('')},[q,filters])
useEffect(()=>{
 function escape(e){if(e.key==='Escape'){if(menu)show(null);else if(!saving)select([])}}
 window.addEventListener('keydown',escape)
 return ()=>window.removeEventListener('keydown',escape)
},[menu,saving])
function toggleRow(login){
 notify('')
 select(prev=>prev.includes(login)?prev.filter(x=>x!==login):[...prev,login])
}
function context(e,p){
 e.preventDefault()
 if(saving)return
 if(p&&!picked.includes(p.login))select([p.login])
 show({left:Math.max(8,Math.min(e.clientX,innerWidth-240)),top:Math.max(8,Math.min(e.clientY,innerHeight-286))})
}
async function applyDecision(Decision){
 show(null);setSaving(true);notify('')
 const targets=rows.filter(p=>picked.includes(p.login)&&p.review.Decision!==Decision)
 const failed=[]
 for(const p of targets){
  try{
   const saved=await api('/'+id+'/participants/'+encodeURIComponent(p.login),{...p.review,Decision})
   update(prev=>prev.map(row=>row.login===saved.login?saved:row))
  }catch{failed.push(p.login)}
 }
 select(failed)
 notify(failed.length?failed.length+' could not be saved and remain selected. Refresh to check for changes.':Decision+' · '+picked.length+' selected participants')
 setSaving(false)
}
let list=rows.filter(p=>(p.name+' '+p.login).toLowerCase().includes(q.toLowerCase())&&Object.entries(filters).every(([k,v])=>!v||(k==='decision'?(p.review.Decision||'Undecided'):String(p[k]??'Unavailable'))===v)).sort((a,b)=>sort[0]==='xp'?(a.xp-b.xp)*sort[1]||a.login.localeCompare(b.login):String(a[sort[0]]).localeCompare(String(b[sort[0]]),undefined,{numeric:true})*sort[1])
useEffect(()=>{
 go(prev=>Math.min(prev,Math.max(0,Math.ceil(list.length/25)-1)))
},[list.length])
useEffect(()=>{
 if(!filters.decision)return
 const visible=new Set(rows.filter(p=>(p.review.Decision||'Undecided')===filters.decision).map(p=>p.login))
 select(prev=>prev.filter(login=>visible.has(login)))
},[rows,filters.decision])
const avg=k=>list.length?(list.reduce((s,p)=>s+Number(p[k]||0),0)/list.length).toFixed(1):"—"
function exportCSV(){
let keys=['name','login','level','xp',...cps,'status','decision','selected','interviewPct']
let csv=[keys,...list.map(p=>keys.map(k=>k==='decision'?p.review.Decision:p[k]))].map(row=>row.map(x=>'"'+String(x??'').replace(/^([\s]*[=+@-])/,"'$1").replaceAll('"','""')+'"').join(',')).join('\r\n')
let a=document.createElement('a');a.href=URL.createObjectURL(new Blob([csv],{type:'text/csv'}));a.download='piscine-'+number+'.csv';a.click();setTimeout(()=>URL.revokeObjectURL(a.href),1000)}
return <><div className="metrics">{Object.entries({'Participants':list.length,'Decided':list.filter(p=>p.review.Decision).length,'Avg. level':avg('level'),'Module enrolled':list.filter(p=>p.selected).length,'Interviewed':list.some(p=>p.interviewed!=null)?list.filter(p=>p.interviewed).length:'—','CP averages':cps.map(avg).join(' / ')}).map(([k,v])=><div key={k}>{k}<h2>{v}</h2></div>)}</div>
<div className="selectionBar" role="status">
{saving?'Saving decisions…':picked.length?<><strong>{picked.length} selected</strong><button onClick={e=>context(e)}>Set decision ▾</button><button onClick={()=>select([])}>Clear selection</button></>:'⌘ + click on Mac or Shift + click on Windows to select participants. Right-click a selected row to set a decision.'}
{notice&&<span>{notice}</span>}</div>
{menu&&<div className="menuCover" onClick={()=>show(null)} onContextMenu={e=>{e.preventDefault();show(null)}}>
<div className="decisionMenu" style={menu} onClick={e=>e.stopPropagation()}>
<small>{picked.length} selected · Set decision</small>
{grades.map((grade,i)=>{const Icon=decisionIcons[i];return <button autoFocus={i===0} key={grade} onClick={()=>applyDecision(grade)}><Icon/>{grade}</button>})}
</div></div>}
{saving&&<div className="menuCover" style={{cursor:'wait'}}/>}
<section className="table" inert={saving}><div className="tools"><label><Search/><input placeholder="Name or login" value={q} onChange={e=>{search(e.target.value);go(0)}}/></label>
{Object.entries({status:'Status',decision:'Decision',cp1:'CP1',cp2:'CP2',cp3:'CP3',selected:'Module'}).map(([k,title])=><select aria-label={title} key={k} onChange={e=>{set({...filters,[k]:e.target.value});go(0)}}><option value="">{title}</option>{(k==='decision'?[...grades,'Undecided']:[...new Set(rows.map(p=>p[k]??'Unavailable'))].sort((a,b)=>a-b)).map(v=><option key={String(v)} value={String(v)}>{title} · {v===true?'Yes':v===false?'No':v}</option>)}</select>)}
{admin&&<button onClick={exportCSV}><Download/> CSV</button>}</div>
<table><thead><tr>{Object.entries({name:'Participant',level:'Level',xp:'XP',cp3:'Checkpoints (CP3)',status:'Suggested',selected:'Module'}).map(([k,t])=><th key={k} onClick={()=>{go(0);order([k,sort[0]===k?-sort[1]:k==='xp'?-1:1])}}>{t} {sort[0]===k?(sort[1]<0?'↓':'↑'):'↕'}</th>)}<th>Decision</th><th/></tr></thead><tbody>
{list.slice(page*25,page*25+25).map(p=><tr key={p.login} className={picked.includes(p.login)?'picked':''} onContextMenu={e=>context(e,p)} onClickCapture={e=>{
 if(e.metaKey||e.shiftKey||e.ctrlKey){e.preventDefault();e.stopPropagation();toggleRow(p.login)}
}} onClick={()=>open(p)}><td><div className="identity"><Avatar p={p} id={id}/><div><button>{p.name||p.login}</button>@{p.login}</div></div></td><td>{p.level??'—'}</td><td>{p.xp?.toLocaleString('en-US')??'—'}</td><td><Scores p={p}/></td><td><b className={p.status}>{p.status}</b>{p.estimatedYear&&<div style={{fontSize:12,marginTop:6}}>Year estimated</div>}</td><td>{p.selected?'Enrolled':'—'}</td><td><Decisions p={p} id={id} update={update}/></td><td><ChevronRight/></td></tr>)}</tbody></table>
<div className="tools">{list.length} participants · Page {page+1}<button disabled={!page} onClick={()=>go(page-1)}>Previous</button><button disabled={(page+1)*25>=list.length} onClick={()=>go(page+1)}>Next</button></div></section>
{person&&<Profile id={id} p={person} admin={admin} close={()=>open(null)} save={async v=>{let result=await api('/'+id+'/participants/'+encodeURIComponent(person.login),v);update(current=>current.map(p=>p.login===result.login?result:p));open(null);go(0)}}/>}</>}
function Profile({p,id,admin,close,save}){
let [v,set]=state(p.review),[error,fail]=state(''),[busy,wait]=state(false)
return <div className="shade"><section className="panel"><button style={{float:'right'}} onClick={close}><X/></button><div className="identity"><Avatar key={p.login} p={p} id={id} large/><div><small>@{p.login}</small><h2>{p.name}</h2></div></div><Scores p={p}/>
<p><b className={p.status}>{p.status}</b> {p.reason}</p>
{Object.entries({'Level':p.level,'Piscine XP':p.xp?.toLocaleString('en-US'),'Last exercise':p.activityPath,'Last submission':date(p.activityTime),'Module enrolled':p.selected?'Yes':'No',...(admin?{'Age at start':p.age,'University':p.university,'Qualification':p.qualification,'Degree':p.degree,'University year':p.review.Year!=null?'Year '+p.review.Year+' (manual)':p.estimatedYear?'Year '+p.detectedYear+(p.detectedYear===4?'+':'')+' (estimated from age)':p.detectedYear?'Year '+p.detectedYear+' (Degree)':'Needs review','Interview':p.interviewPct!=null?p.interviewPct+'%':p.interviewed==null?null:p.interviewed?'Yes':'No','Evaluators':p.evaluatorCount,'Comments':p.commentCount}:{})}).map(([k,x])=><div className="pair" key={k}>{k}<strong>{String(x??'—')}</strong></div>)}
{p.estimatedYear&&<p>Assumes university started at {p.entryAge}. Verify the year before deciding.</p>}<h3>Manual decision</h3>{admin?<form onSubmit={async e=>{e.preventDefault();wait(true);try{await save(v)}catch(e){fail(e.message);wait(false)}}}>
Year override (leave blank for automatic year)<input type="number" min="0" max="12" placeholder={p.detectedYear??'Unknown'} value={v.Year??''} onChange={e=>set({...v,Year:e.target.value===''?null:Number(e.target.value)})}/>
{v.Year!==p.review.Year&&<p>Save to recalculate the suggestion. Your decision stays separate.</p>}
<select value={v.Decision} onChange={e=>set({...v,Decision:e.target.value})}><option value="">Undecided</option>{grades.map(s=><option key={s}>{s}</option>)}</select>
<textarea placeholder="Review notes" value={v.Note} onChange={e=>set({...v,Note:e.target.value})}/>{error}<button className="primary" disabled={busy}>Save review</button></form>:p.review.Decision||'Undecided'}</section></div>}
createRoot(document.getElementById('root')).render(<App/>)
