import { buttonVariants } from "@/components/ui/button";
import { MoveRight } from "lucide-react";
import Link from "next/link";

export default function NotFound() {
  return (
    <>
      <section
        id="not-found"
        className="relative flex min-h-screen w-full items-center justify-center overflow-hidden"
      >
        <div className="relative z-0 mx-auto flex max-w-3xl -translate-y-14 flex-col items-center px-6 text-center">
          <h1 className="text-8xl font-extrabold tracking-tighter sm:text-9xl md:text-[12rem]">
            4<span className="text-primary">0</span>4
          </h1>

          <h2 className="mt-2 text-2xl font-bold tracking-tight sm:text-3xl">
            You've been ghosted.
          </h2>

          <p className="mt-4 max-w-lg text-base text-muted-foreground sm:text-lg">
            Looks like this page doesn't exist or has been moved.
          </p>

          <Link
            href="/inbox"
            className={buttonVariants({
              size: "lg",
              className: "mt-6 font-semibold",
            })}
          >
            Jump to Inbox
            <MoveRight />
          </Link>
        </div>
      </section>
    </>
  );
}
