"use client";

import { useEffect, Suspense } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import { useAuth } from "@/context/AuthContext";

function CallbackContent() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const { login } = useAuth();

  useEffect(() => {
    const token = searchParams.get("token");
    const requires2fa = searchParams.get("requires_2fa") === "true";
    const setupNeeded = searchParams.get("setup_needed") === "true";

    if (token) {
      login(token);
      if (requires2fa) {
        if (setupNeeded) {
          router.push("/auth/setup-2fa");
        } else {
          router.push("/auth/verify-2fa");
        }
      } else {
        router.push("/");
      }
    } else {
      router.push("/login");
    }
  }, [searchParams, login, router]);

  return <div className="text-center mt-20">Completing login...</div>;
}

export default function AuthCallbackPage() {
  return (
    <Suspense fallback={<div className="text-center mt-20">Loading...</div>}>
      <CallbackContent />
    </Suspense>
  );
}
