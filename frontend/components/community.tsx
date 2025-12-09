import { Button } from "@/components/ui/button"
import { Github, MessageSquare, BookOpen, Users } from "lucide-react"
import Link from "next/link"

export function Community() {
  return (
    <section id="community" className="py-20 bg-secondary/30">
      <div className="container mx-auto px-4 sm:px-6 lg:px-8">
        <div className="max-w-4xl mx-auto text-center">
          <h2 className="text-4xl font-bold mb-4">Join the Community</h2>
          <p className="text-xl text-muted-foreground mb-12">
            Be part of a global network of contributors building the future of decentralized storage
          </p>

          <div className="grid sm:grid-cols-2 lg:grid-cols-4 gap-4">
            <Button variant="outline" size="lg" className="h-auto flex-col gap-3 py-6 bg-transparent" asChild>
              <Link href="https://github.com/Ayush-Vish/CloudSync" target="_blank">
                <Github className="h-8 w-8" />
                <div>
                  <div className="font-bold">GitHub</div>
                  <div className="text-xs text-muted-foreground">View Source</div>
                </div>
              </Link>
            </Button>

            <Button variant="outline" size="lg" className="h-auto flex-col gap-3 py-6 bg-transparent" asChild>
              <Link href="https://github.com/Ayush-Vish/CloudSync/discussions" target="_blank">
                <MessageSquare className="h-8 w-8" />
                <div>
                  <div className="font-bold">Discussions</div>
                  <div className="text-xs text-muted-foreground">Join Chat</div>
                </div>
              </Link>
            </Button>

            <Button variant="outline" size="lg" className="h-auto flex-col gap-3 py-6 bg-transparent" asChild>
              <Link href="https://github.com/Ayush-Vish/CloudSync#readme" target="_blank">
                <BookOpen className="h-8 w-8" />
                <div>
                  <div className="font-bold">Documentation</div>
                  <div className="text-xs text-muted-foreground">Learn More</div>
                </div>
              </Link>
            </Button>

            <Button variant="outline" size="lg" className="h-auto flex-col gap-3 py-6 bg-transparent">
              <Users className="h-8 w-8" />
              <div>
                <div className="font-bold">Contributors</div>
                <div className="text-xs text-muted-foreground">Get Involved</div>
              </div>
            </Button>
          </div>
        </div>
      </div>
    </section>
  )
}
