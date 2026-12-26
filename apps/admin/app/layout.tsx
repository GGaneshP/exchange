import { Header } from "@qbit/ui";
import "./globals.css";
export const metadata={title:"Qbit Admin | Locked",description:"Administrative foundation; access disabled."};
export default function RootLayout({children}:{children:React.ReactNode}){return <html lang="en" suppressHydrationWarning><body><Header variant="admin"/>{children}</body></html>}
