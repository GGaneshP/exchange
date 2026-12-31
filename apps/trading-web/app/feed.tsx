"use client";
import { useEffect, useRef, useState } from "react";
import { createChart, CandlestickSeries, HistogramSeries, ColorType, type UTCTimestamp } from "lightweight-charts";

type Frame = {
  Symbol: string; Contract: string; Provider: string; Updated: number; State: string;
  Candles: {Time:number;Open:string;High:string;Low:string;Close:string;Volume:string}[] | null;
  Depth: {Bid:string;BidSize:string;Ask:string;AskSize:string}[] | null;
};
const endpoint = process.env.NEXT_PUBLIC_MARKET_SOCKET;
export function MarketChart({symbol}:{symbol:string}) {
  const root = useRef<HTMLDivElement>(null);
  const [frame,setFrame] = useState<Frame>();
  const [state,setState] = useState("connecting");
  useEffect(()=>{
    if (!root.current || !endpoint) return;
    const styles=getComputedStyle(document.documentElement);
    const css=(v:string)=>styles.getPropertyValue(v).trim();
    const chart=createChart(root.current,{autoSize:true,height:345,
      layout:{background:{type:ColorType.Solid,color:css("--panel")},textColor:css("--muted")},
      grid:{vertLines:{color:css("--line")},horzLines:{color:css("--line")}},
      timeScale:{timeVisible:true,borderVisible:false},rightPriceScale:{borderVisible:false}});
    const series=chart.addSeries(CandlestickSeries,{upColor:"#42ce99",downColor:"#e77585",borderVisible:false,
      wickUpColor:"#42ce99",wickDownColor:"#e77585",priceFormat:{type:"price",precision:symbol==="XRP"?5:2,minMove:symbol==="XRP"?0.00001:0.01}});
    series.priceScale().applyOptions({scaleMargins:{top:0.08,bottom:0.24}});
    const volume=chart.addSeries(HistogramSeries,{priceScaleId:"volume",priceFormat:{type:"volume"},lastValueVisible:false,priceLineVisible:false});
    volume.priceScale().applyOptions({scaleMargins:{top:0.82,bottom:0}});
    let socket:WebSocket, stopped=false, retry=1000, timer=0, last="", updated=0;
    let received=Date.now();
    const watchdog=window.setInterval(()=>{
      if(Date.now()-received>6000){
        setState("disconnected");
        socket.close();
      }
    },1000);
    const connect=()=>{
      received=Date.now();
      socket=new WebSocket(endpoint+"/"+symbol);
      socket.onmessage=({data})=>{
        if(stopped)return;
        const f:Frame=JSON.parse(data);
        if(f.Symbol!==symbol)return;
        received=Date.now();retry=1000;setFrame(f);setState(f.State);
        const bars=f.Candles??[];
        const id=f.Contract+":"+bars.length+":"+f.Updated+":"+bars.at(-1)?.Time;
        if(id===last)return;
        const prices=bars.map(c=>({time:c.Time as UTCTimestamp,open:+c.Open,high:+c.High,low:+c.Low,close:+c.Close}));
        series.setData(prices);
        volume.setData(bars.map(c=>({time:c.Time as UTCTimestamp,value:+c.Volume,color:+c.Close>=+c.Open?"#42ce9970":"#e7758570"})));
        if(!updated&&bars.length){chart.timeScale().fitContent();updated=1}
        last=id;
      };
      socket.onclose=()=>{
        if(stopped)return;
        setState("disconnected");
        timer=window.setTimeout(connect,retry);retry=Math.min(30000,retry*2);
      };
    };
    connect();
    return ()=>{stopped=true;clearInterval(watchdog);clearTimeout(timer);socket.close();chart.remove()};
  },[symbol]);
  const bars=frame?.Candles, bar=bars?.at(-1);
  return <>
    <div className="chart-head"><div><h2>{symbol} / {frame?.Provider==="upstox"?"INR":frame?.Provider==="binance"?"USDT":"—"}</h2>
      <small className="muted">{frame?.Provider} · {frame?.Contract} · 1m UTC</small></div>
      <strong className="chart-price">{state==="live"&&bar?Number(bar.Close).toLocaleString("en-US",{maximumFractionDigits:8}):"—"}</strong></div>
    <div className="chart-toolbar"><span role="status">{state==="live"?"● Live":state.toUpperCase()}</span>
      <span>{bar?new Date(bar.Time*1000).toISOString().slice(11,16)+" UTC · Vol "+Number(bar.Volume):"Waiting for provider"}</span></div>
    <div ref={root} style={{height:345,width:"100%"}} role="img" aria-label={symbol+" price and volume"}/>
    {state!=="live"&&bar&&<small>Historical candles only · current price unavailable</small>}
    {state==="live"&&frame?.Depth?.length?<table className="depth"><thead><tr><th>Bid size</th><th>Bid</th><th>Ask</th><th>Ask size</th></tr></thead>
      <tbody>{frame.Depth.map((l,i)=><tr key={i}><td>{Number(l.BidSize)}</td><td>{Number(l.Bid)}</td><td>{Number(l.Ask)}</td><td>{Number(l.AskSize)}</td></tr>)}</tbody></table>:null}
  </>;
}
