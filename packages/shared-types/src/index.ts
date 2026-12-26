export type Segment = "crypto" | "commodity";
export type Provider = "binance" | "upstox";
export interface Instrument {
  symbol: string; name: string; segment: Segment; provider: Provider;
  reference_price: string; currency: "USD" | "INR"; synthetic: true;
}
export const instruments: readonly Instrument[] = [
  {symbol:"BTC",name:"Bitcoin",segment:"crypto",provider:"binance",reference_price:"89240.00",currency:"USD",synthetic:true},
  {symbol:"ETH",name:"Ethereum",segment:"crypto",provider:"binance",reference_price:"3148.00",currency:"USD",synthetic:true},
  {symbol:"SOL",name:"Solana",segment:"crypto",provider:"binance",reference_price:"148.50",currency:"USD",synthetic:true},
  {symbol:"XRP",name:"XRP",segment:"crypto",provider:"binance",reference_price:"2.14",currency:"USD",synthetic:true},
  {symbol:"BNB",name:"BNB",segment:"crypto",provider:"binance",reference_price:"684.20",currency:"USD",synthetic:true},
  {symbol:"GOLD",name:"Gold",segment:"commodity",provider:"upstox",reference_price:"75640.00",currency:"INR",synthetic:true},
  {symbol:"SILVER",name:"Silver",segment:"commodity",provider:"upstox",reference_price:"92480.00",currency:"INR",synthetic:true},
  {symbol:"CRUDEOIL",name:"Crude Oil",segment:"commodity",provider:"upstox",reference_price:"6180.00",currency:"INR",synthetic:true},
  {symbol:"NATURALGAS",name:"Natural Gas",segment:"commodity",provider:"upstox",reference_price:"248.50",currency:"INR",synthetic:true}
];
export function formatPrice(value: Instrument) {
  return new Intl.NumberFormat(value.currency==="INR"?"en-IN":"en-US",{style:"currency",currency:value.currency,minimumFractionDigits:2}).format(Number(value.reference_price));
}
