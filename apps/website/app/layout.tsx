import type { Metadata } from "next";
import { Header, Footer } from "@qbit/ui";
import "./globals.css";
export const metadata:Metadata={title:"Qbit Exchange | Multi-Asset Futures",description:"Next-generation multi-asset futures trading platform. Development sandbox."};
export default function RootLayout({children}:{children:React.ReactNode}){return <html lang="en" suppressHydrationWarning><body><Header tradeUrl={process.env.NEXT_PUBLIC_TRADING_URL||"http://localhost:3001"}/>{children}<Footer/></body></html>}
