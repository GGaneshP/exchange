import { Notice } from "@qbit/ui";
const sections:Record<string,{title:string;panels:string[]}> = {
 dashboard:{title:"Dashboard",panels:["System overview","Operational activity","Service status"]},
 customers:{title:"Customer management",panels:["User directory","KYC sandbox","Account status"]},
 markets:{title:"Market management",panels:["Instruments","Contracts","Provider health"]},
 providers:{title:"API configuration",panels:["Binance read-only","Upstox read-only","Credentials (server only)"]},
 finance:{title:"Financial sandbox",panels:["Deposits","Withdrawals","Reconciliation"]},
 risk:{title:"Risk management",panels:["Risk limits","Position monitoring","Emergency kill switch"]},
 health:{title:"System health",panels:["API","PostgreSQL","Redis"]},
 audit:{title:"Audit logs",panels:["Activity log","Access controls","Audit export"]}
};
export default async function ProtectedPage({params}:{params:Promise<{section:string}>}){const {section}=await params;const model=sections[section]||sections.dashboard;return <main className="page"><div className="page-heading"><h1>{model.title}</h1></div><Notice>Protected layout only. No administrative operations are active.</Notice><div className="feature-grid" style={{marginTop:20}}>{model.panels.map(title=><article className="panel" key={title}><h2>{title}</h2><p className="muted">Locked until administrator authentication.</p></article>)}</div></main>}
