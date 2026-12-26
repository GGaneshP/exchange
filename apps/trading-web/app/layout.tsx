import { Header } from "@qbit/ui";
import "./globals.css";
export const metadata={title:"Qbit Trading Workspace",description:"Synthetic multi-asset trading preview"};
export default function RootLayout({children}:{children:React.ReactNode}){return <html lang="en" suppressHydrationWarning><body><Header variant="trading"/>{children}</body></html>}
