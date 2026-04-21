"use client";

import { useState, useEffect } from "react";
import { useAuth } from "@/context/AuthContext";
import { useRouter } from "next/navigation";
import { ShieldCheck } from "lucide-react";

export default function Setup2FAPage() {
  const [setupData, setSetupData] = useState<{ secret: string; url: string } | null>(null);
  const [code, setCode] = useState("");
  const [error, setError] = useState("");
  const { token, login } = useAuth();
  const router = useRouter();

  useEffect(() => {
    if (!token) return;
    fetch("http://localhost:8080/v1/auth/setup-2fa/totp", {
      method: "POST",
      headers: { Authorization: `Bearer ${token}` },
    })
      .then((res) => res.json())
      .then(setSetupData);
  }, [token]);

  const handleVerify = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    try {
      const res = await fetch("http://localhost:8080/v1/auth/setup-2fa/totp/verify", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          Authorization: `Bearer ${token}`,
        },
        body: JSON.stringify({ code }),
      });
      const data = await res.json();
      if (res.ok) {
        login(data.token); // Full token
        router.push("/");
      } else {
        setError(data.error || "Verification failed");
      }
    } catch (err) {
      setError("Failed to connect to server");
    }
  };

  if (!setupData) return <div className="text-center mt-20">Loading...</div>;

  return (
    <div className="min-h-screen flex items-center justify-center bg-gray-50 py-12 px-4 sm:px-6 lg:px-8">
      <div className="max-w-md w-full space-y-8">
        <div>
          <ShieldCheck className="mx-auto h-12 w-12 text-blue-600" />
          <h2 className="mt-6 text-center text-3xl font-extrabold text-gray-900">
            Setup Two-Factor Authentication
          </h2>
          <p className="mt-2 text-center text-sm text-gray-600">
            Scan the QR code below or enter the secret manually into your authenticator app.
          </p>
        </div>

        <div className="bg-white p-6 rounded-lg shadow-sm border border-gray-200 space-y-4">
          <div className="flex justify-center">
            <div className="p-4 bg-gray-100 rounded break-all text-xs font-mono">
              {setupData.url}
            </div>
          </div>
          <div className="text-center">
            <span className="text-sm font-medium text-gray-700">Secret: </span>
            <code className="text-blue-600">{setupData.secret}</code>
          </div>

          <form onSubmit={handleVerify} className="space-y-4">
            {error && <div className="text-red-500 text-center text-sm">{error}</div>}
            <div>
              <input
                type="text"
                required
                className="appearance-none rounded-md relative block w-full px-3 py-2 border border-gray-300 placeholder-gray-500 text-gray-900 focus:outline-none focus:ring-blue-500 focus:border-blue-500 sm:text-sm"
                placeholder="Enter 6-digit code"
                value={code}
                onChange={(e) => setCode(e.target.value)}
              />
            </div>
            <button
              type="submit"
              className="w-full flex justify-center py-2 px-4 border border-transparent text-sm font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-blue-500"
            >
              Verify and Finish
            </button>
          </form>
        </div>
      </div>
    </div>
  );
}
