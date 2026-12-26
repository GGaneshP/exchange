import { Header } from "@qbit/ui";
import "./globals.css";
export const metadata={title:"Qbit Admin | Staff",description:"Administrator sign-in with MFA."};
export default function RootLayout({children}:{children:React.ReactNode}){return <html lang="en" suppressHydrationWarning><body><Header variant="admin"/>{children}</body></html>}
