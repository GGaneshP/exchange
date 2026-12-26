import { MarketTable, Notice } from "@qbit/ui";
import { instruments } from "@qbit/shared-types";
export default function Markets(){return <main className="page"><div className="page-heading"><h1>Market watch</h1><a className="q-button q-outline" href="/">Trading workspace</a></div><Notice>Catalog only. Prices are synthetic and provider integrations are not active.</Notice><div style={{marginTop:20}}><MarketTable items={instruments}/></div></main>}
