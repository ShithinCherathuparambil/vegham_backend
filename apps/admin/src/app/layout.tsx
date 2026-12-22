import type { Metadata } from "next";
import "./globals.css";
import { Providers } from "./providers";

export const metadata: Metadata = {
  title: "Vegham Admin Console",
  description: "Vegham operations and shop administration console",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body className="min-h-screen bg-[#F7F8EF] text-[#101713] antialiased">
        <Providers>{children}</Providers>
      </body>
    </html>
  );
}
