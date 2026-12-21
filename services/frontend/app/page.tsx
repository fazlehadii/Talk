import { buttonVariants } from "@/components/ui/button";
import { MoveRight } from "lucide-react";
import Link from "next/link";

export default function Home() {
  return (
    <section
      id="home"
      className="relative min-h-screen w-full overflow-hidden flex items-center justify-center"
    >
      <div className="relative z-0 mx-auto flex max-w-3xl flex-col items-center -translate-y-14 px-10">
        <h1 className="text-4xl font-bold tracking-tight sm:text-5xl md:text-6xl lg:text-7xl">
          Talk.
          <span className="text-primary"> Instantly.</span>
        </h1>

        <p className="mt-4 md:mt-6 max-w-lg text-base text-muted-foreground sm:text-lg text-center">
          One app for every conversation — secure, fast, and minimal.
        </p>

        <Link
          href="/inbox"
          className={buttonVariants({
            size: "lg",
            className: "mt-4 md:mt-6 font-semibold",
          })}
        >
          Go to Inbox
          <MoveRight />
        </Link>
      </div>

      <div className="absolute bottom-0 left-0 w-full h-[150px] sm:h-[190px] md:h-[260px] lg:h-[300px] pointer-events-none -z-10">
        <img src="/hero.svg" alt="" className="block w-full h-full" />
        {/* make sure to paste hero img as inline svg and elsewhere where needed too */}
      </div>
    </section>
  );
}
