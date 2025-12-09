import { AlertTriangle, Shield } from "lucide-react"

export function WhyCloudSync() {
  return (
    <section className="py-20 border-t border-border/40">
      <div className="container mx-auto px-4 sm:px-6 lg:px-8">
        <div className="max-w-5xl mx-auto">
          <div className="grid md:grid-cols-2 gap-12 items-center">
            <div>
              <div className="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-destructive/10 border border-destructive/20 mb-4">
                <AlertTriangle className="h-4 w-4 text-destructive" />
                <span className="text-sm text-destructive font-medium">The Problem</span>
              </div>
              <h2 className="text-3xl font-bold mb-4 text-balance">
                Centralized cloud storage is expensive, vulnerable, and controlled by a few big players.
              </h2>
            </div>

            <div>
              <div className="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-primary/10 border border-primary/20 mb-4">
                <Shield className="h-4 w-4 text-primary" />
                <span className="text-sm text-primary font-medium">The Solution</span>
              </div>
              <h2 className="text-3xl font-bold mb-4 text-balance">
                CloudSync turns the internet into your cloud — secure, affordable, and owned by the people.
              </h2>
            </div>
          </div>
        </div>
      </div>
    </section>
  )
}
