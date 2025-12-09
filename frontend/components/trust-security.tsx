import { Shield, Lock, Copy, Github } from "lucide-react"
import { Card } from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"

export function TrustSecurity() {
  return (
    <section className="py-20 border-t border-border/40">
      <div className="container mx-auto px-4 sm:px-6 lg:px-8">
        <div className="max-w-4xl mx-auto">
          <div className="text-center mb-12">
            <h2 className="text-4xl font-bold mb-4">Trust & Security</h2>
            <p className="text-xl text-muted-foreground">Enterprise-grade security with complete transparency</p>
          </div>

          <div className="grid sm:grid-cols-2 gap-6 mb-8">
            <Card className="p-6 bg-card border-border">
              <Lock className="h-8 w-8 text-primary mb-4" />
              <h3 className="text-xl font-bold mb-2">AES-256 Encryption</h3>
              <p className="text-muted-foreground leading-relaxed">
                Military-grade encryption ensures your data is secure at rest and in transit.
              </p>
            </Card>

            <Card className="p-6 bg-card border-border">
              <Shield className="h-8 w-8 text-primary mb-4" />
              <h3 className="text-xl font-bold mb-2">TLS in Transit</h3>
              <p className="text-muted-foreground leading-relaxed">
                All data transfers are protected with TLS 1.3 encryption protocols.
              </p>
            </Card>

            <Card className="p-6 bg-card border-border">
              <Copy className="h-8 w-8 text-primary mb-4" />
              <h3 className="text-xl font-bold mb-2">Data Replication</h3>
              <p className="text-muted-foreground leading-relaxed">
                Files are replicated across multiple nodes for redundancy and availability.
              </p>
            </Card>

            <Card className="p-6 bg-card border-border">
              <Github className="h-8 w-8 text-primary mb-4" />
              <h3 className="text-xl font-bold mb-2">Open Source</h3>
              <p className="text-muted-foreground leading-relaxed">
                Fully transparent codebase. Audit our security yourself on GitHub.
              </p>
            </Card>
          </div>

          <div className="flex flex-wrap items-center justify-center gap-3">
            <Badge variant="secondary" className="px-4 py-2 text-sm">
              Zero-Knowledge Architecture
            </Badge>
            <Badge variant="secondary" className="px-4 py-2 text-sm">
              End-to-End Encrypted
            </Badge>
            <Badge variant="secondary" className="px-4 py-2 text-sm">
              GDPR Compliant
            </Badge>
            <Badge variant="secondary" className="px-4 py-2 text-sm">
              SOC 2 Type II
            </Badge>
          </div>
        </div>
      </div>
    </section>
  )
}
