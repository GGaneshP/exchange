"use client";
import { useEffect,useRef } from "react";
import { createChart, CandlestickSeries, ColorType, type UTCTimestamp } from "lightweight-charts";
import type { Instrument } from "@qbit/shared-types";
// A deterministic *visual-only* synthetic series; not a reference feed or authoritative financial calculation.
function candles(price:number){
 let current=1;
 const series=Array.from({length:70},(_,i)=>{const open=current;const close=open*(1+(Math.sin(i*1.87)+Math.sin(i*.52))*.004+.0009);current=close;return{time:(1735689600+i*3600) as UTCTimestamp,open,high:Math.max(open,close)*1.003,low:Math.min(open,close)*.997,close}});
 const scale=price/current;
 const round=(value:number)=>Math.round(value*scale*100)/100;
 return series.map((c)=>({...c,open:round(c.open),high:round(c.high),low:round(c.low),close:round(c.close)}));
}
export function Chart({instrument}:{instrument:Instrument}){const el=useRef<HTMLDivElement>(null);useEffect(()=>{if(!el.current)return;const root=el.current;const styles=getComputedStyle(document.documentElement);const css=(v:string)=>styles.getPropertyValue(v).trim();const chart=createChart(root,{autoSize:true,height:345,layout:{background:{type:ColorType.Solid,color:css("--panel")},textColor:css("--muted")},grid:{vertLines:{color:css("--line")},horzLines:{color:css("--line")}},rightPriceScale:{borderColor:css("--line")},timeScale:{borderColor:css("--line"),timeVisible:true},localization:{locale:"en-US"}});const s=chart.addSeries(CandlestickSeries,{upColor:"#42ce99",downColor:"#e77585",borderVisible:false,wickUpColor:"#42ce99",wickDownColor:"#e77585"});s.setData(candles(Number(instrument.reference_price)));chart.timeScale().fitContent();const mo=new MutationObserver(()=>{const st=getComputedStyle(document.documentElement);chart.applyOptions({layout:{background:{type:ColorType.Solid,color:st.getPropertyValue("--panel").trim()},textColor:st.getPropertyValue("--muted").trim()},grid:{vertLines:{color:st.getPropertyValue("--line").trim()},horzLines:{color:st.getPropertyValue("--line").trim()}}})});mo.observe(document.documentElement,{attributes:true,attributeFilter:["data-theme"]});return()=>{mo.disconnect();chart.remove()}},[instrument]);return <div ref={el} style={{height:345,width:"100%",minWidth:0}} role="img" aria-label={"Synthetic candlesticks for "+instrument.symbol}/>}
