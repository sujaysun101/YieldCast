import Link from "next/link";
import { SignInButton, SignUpButton, UserButton, ClerkLoaded } from "@clerk/nextjs";


const features = [
  {
    step: "01",
    title: "Psychographic Audience Analysis",
    description:
      "We ingest your RSS feed and recent transcripts, then map the deep interests, values, and buying behaviours of your listeners — not just age and gender.",
    bullets: ["Content theme extraction", "Listener persona generation", "Engagement signal scoring"],
  },
  {
    step: "02",
    title: "AI Brand Matching & Lead Gen",
    description:
      "Our model cross-references your audience profile against brands actively looking for niche podcast placements. No cold Googling required.",
    bullets: ["Real-time brand database scan", "Fit-score ranking 0–100", "Direct decision-maker contacts"],
  },
  {
    step: "03",
    title: "Personalised Pitch Decks & Outreach",
    description:
      "Generate a full sponsor pitch and bespoke cold emails for each matched brand in seconds. Edit inline, export as text, or send directly.",
    bullets: ["Per-brand email personalisation", "Follow-up sequence drafts", "One-click export"],
  },
];

const highlights = [
  "Analyses your podcast content",
  "Profiles your audience",
  "Matches you with niche brands",
  "Drafts your sponsor pitch",
];

export default function LandingPage() {
  return (
    <div className="min-h-screen bg-[#020817] overflow-x-hidden">
      {/* Navbar */}
      <nav className="fixed top-0 inset-x-0 z-50 border-b border-white/10 bg-[#020817]/80 backdrop-blur-md">
        <div className="max-w-6xl mx-auto px-4 h-16 flex items-center justify-between">
          <div className="flex items-center gap-2 font-bold text-lg text-white">
            <svg className="w-5 h-5 text-emerald-500" fill="currentColor" viewBox="0 0 24 24">
              <path d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm-1 14H9V8h2v8zm4 0h-2V8h2v8z"/>
            </svg>
            YieldCast
          </div>
          <div className="hidden md:flex items-center gap-8 text-sm text-white/60">
            <a href="#features" className="hover:text-white transition-colors">Features</a>
          </div>
          <div className="flex items-center gap-3">
            <ClerkLoaded>
              <SignInButton mode="redirect">
                <button className="btn-ghost text-sm py-2 px-4">Log in</button>
              </SignInButton>
              <SignUpButton mode="redirect">
                <button className="btn-primary text-sm py-2 px-4">Get started</button>
              </SignUpButton>
              <UserButton appearance={{ elements: { avatarBox: "w-8 h-8" } }} />
            </ClerkLoaded>
          </div>
        </div>
      </nav>

      {/* Hero */}
      <section className="relative pt-36 pb-24 px-4 flex flex-col items-center text-center">
        <div className="absolute top-0 left-1/2 -translate-x-1/2 w-[800px] h-[500px] rounded-full blur-3xl pointer-events-none"
          style={{ background: "radial-gradient(ellipse, rgba(16,185,129,0.08) 0%, transparent 70%)" }} />

        <div className="inline-flex items-center gap-2 bg-emerald-500/10 border border-emerald-500/25 rounded-full px-4 py-1.5 text-emerald-400 text-sm font-medium mb-8">
          <span className="w-1.5 h-1.5 bg-emerald-400 rounded-full animate-pulse" />
          Now in public beta
        </div>

        <h1 className="text-5xl md:text-7xl font-extrabold text-white leading-tight tracking-tight max-w-4xl">
          Stop pitching cold.{" "}
          <span className="text-emerald-400">Start closing sponsors.</span>
        </h1>

        <p className="mt-6 text-lg md:text-xl text-white/55 max-w-2xl leading-relaxed">
          YieldCast analyses your podcast content, profiles your audience, matches you with niche brands,
          and writes the pitch — so you can monetise the engaged community you&apos;ve already built.
        </p>

        <div className="mt-10 flex flex-col sm:flex-row gap-4">
          <Link href="/dashboard" className="btn-primary flex items-center gap-2 text-base px-8 py-4">
            Generate Your First Pitch Deck
            <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M17 8l4 4m0 0l-4 4m4-4H3" />
            </svg>
          </Link>
          <button className="btn-ghost flex items-center gap-2 text-base">
            <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M14.752 11.168l-3.197-2.132A1 1 0 0010 9.87v4.263a1 1 0 001.555.832l3.197-2.132a1 1 0 000-1.664z" />
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
            </svg>
            See a live demo
          </button>
        </div>

        {/* What YieldCast does */}
        <div className="mt-20 grid grid-cols-2 md:grid-cols-4 gap-8 w-full max-w-3xl">
          {highlights.map((h) => (
            <div key={h} className="flex flex-col items-center">
              <span className="text-white/60 text-base font-medium mt-1 text-center">{h}</span>
            </div>
          ))}
        </div>
      </section>

      {/* Features */}
      <section id="features" className="py-24 px-4">
        <div className="max-w-6xl mx-auto">
          <div className="text-center mb-16">
            <p className="text-emerald-400 text-sm font-semibold uppercase tracking-widest mb-3">How it works</p>
            <h2 className="text-4xl md:text-5xl font-bold text-white">
              Three steps from transcript{" "}
              <span className="text-white/40">to signed deal.</span>
            </h2>
          </div>
          <div className="grid md:grid-cols-3 gap-6">
            {features.map((f) => (
              <div key={f.step} className="card p-7 group hover:border-emerald-500/30 transition-all duration-300 hover:-translate-y-1">
                <span className="text-4xl font-black text-emerald-500/20 group-hover:text-emerald-500/40 transition-colors">{f.step}</span>
                <h3 className="text-xl font-bold text-white mt-3 mb-3">{f.title}</h3>
                <p className="text-white/50 text-sm leading-relaxed mb-5">{f.description}</p>
                <ul className="space-y-2">
                  {f.bullets.map((b) => (
                    <li key={b} className="flex items-center gap-2 text-sm text-white/65">
                      <span className="w-1.5 h-1.5 rounded-full bg-emerald-500 flex-shrink-0" />
                      {b}
                    </li>
                  ))}
                </ul>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* Final CTA */}
      <section className="py-24 px-4">
        <div className="max-w-3xl mx-auto text-center">
          <div className="card p-12 relative overflow-hidden" style={{ boxShadow: "0 0 80px -20px rgba(16,185,129,0.2)" }}>
            <div className="absolute inset-0 bg-gradient-to-br from-emerald-500/5 to-transparent pointer-events-none" />
            <h2 className="text-4xl font-bold text-white mb-4">
              Your audience is already worth{" "}
              <span className="text-emerald-400">more than you think.</span>
            </h2>
            <p className="text-white/50 mb-8 text-lg">
              Stop leaving sponsorship revenue on the table because you don&apos;t have time to pitch. Let the AI do the work.
            </p>
            <Link href="/dashboard" className="btn-primary inline-flex items-center gap-2 text-base px-8 py-4">
              Generate Your First Pitch Deck
              <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M17 8l4 4m0 0l-4 4m4-4H3" />
              </svg>
            </Link>
          </div>
        </div>
      </section>

      {/* Footer */}
      <footer className="border-t border-white/10 py-8 px-4">
        <div className="max-w-6xl mx-auto flex flex-col md:flex-row items-center justify-between gap-4 text-white/30 text-sm">
          <div className="font-bold text-white/50 flex items-center gap-2">
            <svg className="w-4 h-4 text-emerald-500" fill="currentColor" viewBox="0 0 24 24">
              <path d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm-1 14H9V8h2v8zm4 0h-2V8h2v8z"/>
            </svg>
            YieldCast
          </div>
          <p>© 2025 YieldCast. All rights reserved.</p>
          <div className="flex gap-6">
            <a href="#" className="hover:text-white transition-colors">Privacy</a>
            <a href="#" className="hover:text-white transition-colors">Terms</a>
          </div>
        </div>
      </footer>
    </div>
  );
}
