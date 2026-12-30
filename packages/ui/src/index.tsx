"use client";
import { useEffect, useState, type ComponentProps, type ReactNode } from "react";
import { Slot } from "@radix-ui/react-slot";
import { clsx } from "clsx";
import { twMerge } from "tailwind-merge";
import { Moon, Sun, ArrowUpRight, ShieldCheck, Menu, X } from "lucide-react";
import { formatPrice, type Instrument } from "@qbit/shared-types";
export function cn(...values: Parameters<typeof clsx>) { return twMerge(clsx(...values)); }
// Shadcn-style, accessible Slot-based primitive. Local styles; no vendor UI copies.
export function Button({asChild=false,variant="primary",className,...props}:ComponentProps<"button">&{asChild?:boolean;variant?:"primary"|"outline"|"ghost"}) {
 const Comp=asChild?Slot:"button"; return <Comp className={cn("q-button","q-"+variant,className)} {...props}/>;
}
export function Wordmark(){return <span className="wordmark"><span className="brandmark"><span/><span/><span/></span><span>Qbit<span className="brand-accent">.</span><small>EXCHANGE</small></span></span>}
export function ThemeToggle(){
 const [light,setLight]=useState(false);
 useEffect(()=>{const saved=localStorage.getItem("qbit-theme")==="light";document.documentElement.dataset.theme=saved?"light":"dark";setLight(saved)},[]);
 return <button type="button" className="icon-button" aria-label={light?"Switch to dark theme":"Switch to light theme"} onClick={()=>{const next=!light;setLight(next);document.documentElement.dataset.theme=next?"light":"dark";localStorage.setItem("qbit-theme",next?"light":"dark")}}>{light?<Moon size={18}/>:<Sun size={18}/>}</button>;
}
export function Header({variant="public",tradeUrl="http://localhost:3001"}:{variant?:"public"|"trading"|"admin";tradeUrl?:string}){
 const [open,setOpen]=useState(false);
 const links=variant==="public"?[["Markets","/markets"],["Trading preview",tradeUrl],["Security","/#security"]]:variant==="trading"?[["Overview","/"],["Markets","/markets"],["Wallet","/wallet"],["Profile","/profile"]]:[];
 return <header className="topbar"><a href="/" aria-label="Qbit Exchange home"><Wordmark/></a><nav aria-label="Main navigation" className={open?"nav-links open":"nav-links"}>{links.map(([text,url])=><a key={text} href={url}>{text}</a>)}</nav><div className="top-actions"><span className="sandbox-pill"><span/> Sandbox</span><ThemeToggle/>{variant==="public"&&<a className="q-button q-outline login-link" href="/login">Sign in</a>}<button className="icon-button mobile-menu" aria-expanded={open} aria-label="Toggle navigation" onClick={()=>setOpen(!open)}>{open?<X size={19}/>:<Menu size={19}/>}</button></div></header>
}
export function Notice({children}:{children:ReactNode}){return <div className="notice"><ShieldCheck size={18}/><span>{children}</span></div>}
export function MarketTable({items,onSelect}:{items:readonly Instrument[];onSelect?:(item:Instrument)=>void}){
 return <div className="market-table-wrap"><table className="market-table"><thead><tr><th>Instrument</th><th>Segment</th><th>Preview price</th><th>Reference provider</th>{onSelect&&<th/>}</tr></thead><tbody>{items.map(i=><tr key={i.symbol}><td><div className="instrument"><span className={"coin coin-"+i.segment}>{i.symbol.slice(0,2)}</span><span><strong>{i.symbol}</strong><small>{i.name}</small></span></div></td><td>{i.segment==="crypto"?"Crypto":"MCX"}</td><td className="number">{formatPrice(i)}</td><td><span className="provider">{i.provider==="binance"?"Binance":"Upstox"}</span></td>{onSelect&&<td><button className="icon-button" aria-label={"View "+i.symbol} onClick={()=>onSelect(i)}><ArrowUpRight size={17}/></button></td>}</tr>)}</tbody></table></div>
}
export function Footer(){return <footer className="footer"><Wordmark/><span>Qbit Exchange · Development sandbox</span><div><a href="/terms">Terms</a><a href="/privacy">Privacy</a></div></footer>}
export {Access,Account} from "./account";
