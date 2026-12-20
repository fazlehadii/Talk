import Link from "next/link";
import { Button } from "../ui/button";

export default function Navbar() {
  return (
    <>
      <nav
        className="
          fixed top-0 z-50 isolate
          flex w-full items-center justify-between
          border-b border-white/10
          bg-secondary/40
          before:pointer-events-none
          before:absolute before:inset-0 before:-z-1
          before:rounded-[inherit]
          before:backdrop-blur-2xl
          before:backdrop-saturate-150
          p-2 px-4 md:px-6
        "
      >
        <div className="h-8 w-8">
          <Link href={"/"}>
            <img
              src="/icon.svg"
              alt="logo"
              className="min-h-8 min-w-8 h-full w-full"
            />
          </Link>
        </div>

        <div className="buttons space-x-2">
          <Button>Signup</Button>
          <Button variant="outline">Login</Button>
        </div>
      </nav>
    </>
  );
}
