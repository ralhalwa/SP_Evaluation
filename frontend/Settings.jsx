import React,{useState,useEffect} from 'react'
import {X,RotateCcw} from 'lucide-react'

export default function Settings({api,close,saved}){
 const [v,set]=useState(null),[defaults,reset]=useState(null),[busy,wait]=useState(false),[error,fail]=useState('')
 useEffect(()=>{api('/settings').then(d=>{set(d.values);reset(d.defaults)}).catch(e=>fail(e.message))},[])
 async function submit(e){
  e.preventDefault();wait(true);fail('')
  try{await api('/settings',v);saved()}catch(e){fail(e.message);wait(false)}
 }
 function field(key,label,max,min=0){
  return <label className="pair" key={key}>{label}
   <input type="number" required min={min} max={max} value={v[key]} onChange={e=>set({...v,[key]:e.target.value===''?'':Number(e.target.value)})}/>
  </label>
 }
 const invalid=v&&(v.Retry2>v.CP2||v.Retry3>v.CP3||v.Compensate<v.CP3)
 return <div className="shade"><section className="panel settings" role="dialog" aria-label="Evaluation settings">
 <button style={{float:'right'}} onClick={close} aria-label="Close"><X/></button>
 <small>ALL PISCINES</small><h2>Evaluation settings</h2>
 <p>Saving recalculates suggestions. Manual decisions and year overrides stay unchanged.</p>
 {!v&&!error&&'Loading…'}
 {v&&<form onSubmit={submit}>
 <h3>Eligibility</h3>
 {field('Age','Minimum age at start',100,1)}
 {field('Year','Minimum university year',4,1)}
 {field('Entry','Assumed age in year 1',100,1)}
 <p>Entry age is used only when Degree has no year. Estimates stop at year 4+.</p>
 <h3>Pass requirements</h3>
 {field('CP1','CP1 minimum / 5 · 0 ignores CP1',5)}
 {field('CP2','CP2 target / 7',7)}
 {field('CP3','CP3 target / 12',12)}
 {field('Compensate','CP3 if CP2 falls short / 12',12,v.CP3)}
 <h3>Retest minimums</h3>
 <p>Both minimums must be met if the pass targets are missed. Eligibility and CP1 still apply.</p>
 {field('Retry2','CP2 minimum / 7',v.CP2)}
 {field('Retry3','CP3 minimum / 12',v.CP3)}
 {invalid?<p role="alert">Keep retest minimums at or below pass targets and the compensation score at or above the CP3 target.</p>:
 <article style={{background:'#f4f6fb',padding:18}}><small>PREVIEW · ELIGIBLE WITH CP1 MET</small>
 {[[4,5],[3,5],[3,6]].map(([b,c])=><div className="pair" key={b+'-'+c}>CP2 {b} · CP3 {c}<strong>{(b>=v.CP2?c>=v.CP3:c>=v.Compensate)?'Pass':b>=v.Retry2&&c>=v.Retry3?'Retest':'Fail'}</strong></div>)}</article>}
 {error&&<p role="alert">{error}</p>}
 <div className="actions"><button type="button" disabled={busy} onClick={()=>{set(defaults);fail('')}}><RotateCcw/>Back to defaults</button><button className="primary" disabled={busy||invalid}>{busy?'Saving…':'Save rules'}</button></div>
 </form>}
 {!v&&error&&<p role="alert">{error}</p>}
 </section></div>
}
