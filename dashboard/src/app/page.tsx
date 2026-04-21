"use client";

import { useEffect, useState } from "react";
import { Mail, Send, AlertCircle, RefreshCw, Eye, Shield, LogOut, User } from "lucide-react";
import Link from "next/link";
import { useAuth } from "@/context/AuthContext";

interface Email {
  ID: number;
  CreatedAt: string;
  Subject: string;
  From: string;
  To: string;
  Status: string;
  Service?: {
    Name: string;
  };
}

export default function Dashboard() {
  const [emails, setEmails] = useState<Email[]>([]);
  const [loading, setLoading] = useState(true);
  const { user, token, logout } = useAuth();

  const fetchEmails = async () => {
    if (!token) return;
    try {
      const res = await fetch("http://localhost:8080/v1/emails", {
        headers: { Authorization: `Bearer ${token}` },
      });
      const data = await res.json();
      setEmails(data || []);
    } catch (err) {
      console.error("Failed to fetch emails:", err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (token) {
      fetchEmails();
      const interval = setInterval(fetchEmails, 5000);
      return () => clearInterval(interval);
    }
  }, [token]);

  const resendEmail = async (id: number) => {
    if (!token) return;
    try {
      await fetch(`http://localhost:8080/v1/emails/${id}/resend`, {
        method: "POST",
        headers: { Authorization: `Bearer ${token}` },
      });
      fetchEmails();
    } catch (err) {
      console.error("Failed to resend email:", err);
    }
  };

  return (
    <div className="min-h-screen bg-gray-50 p-8">
      <div className="max-w-6xl mx-auto">
        <header className="flex justify-between items-center mb-8">
          <div>
            <h1 className="text-3xl font-bold text-gray-900">Email Gateway Dashboard</h1>
            <p className="text-gray-500">Monitor and manage your outbound emails</p>
          </div>
          <div className="flex gap-4">
            {user && (
              <div className="flex items-center gap-2 mr-4 text-sm text-gray-600">
                <User className="w-4 h-4" />
                {user.email}
              </div>
            )}
            <Link 
              href="/services"
              className="flex items-center gap-2 bg-white px-4 py-2 rounded-lg shadow-sm border border-gray-200 hover:bg-gray-50 text-sm"
            >
              <Shield className="w-4 h-4" />
              Manage Services
            </Link>
            <button 
              onClick={fetchEmails}
              className="flex items-center gap-2 bg-white px-4 py-2 rounded-lg shadow-sm border border-gray-200 hover:bg-gray-50 text-sm"
            >
              <RefreshCw className={`w-4 h-4 ${loading ? 'animate-spin' : ''}`} />
              Refresh
            </button>
            <button 
              onClick={logout}
              className="flex items-center gap-2 bg-red-50 text-red-600 px-4 py-2 rounded-lg shadow-sm border border-red-100 hover:bg-red-100 text-sm"
            >
              <LogOut className="w-4 h-4" />
              Logout
            </button>
          </div>
        </header>

        <div className="bg-white rounded-xl shadow-sm border border-gray-200 overflow-hidden">
          <table className="w-full text-left border-collapse">
            <thead>
              <tr className="bg-gray-50 border-bottom border-gray-200">
                <th className="px-6 py-4 font-semibold text-gray-700">Subject</th>
                <th className="px-6 py-4 font-semibold text-gray-700">Service</th>
                <th className="px-6 py-4 font-semibold text-gray-700">From / To</th>
                <th className="px-6 py-4 font-semibold text-gray-700">Status</th>
                <th className="px-6 py-4 font-semibold text-gray-700">Sent At</th>
                <th className="px-6 py-4 font-semibold text-gray-700">Actions</th>
              </tr>
            </thead>
            <tbody>
              {emails.length === 0 ? (
                <tr>
                  <td colSpan={6} className="px-6 py-12 text-center text-gray-500">
                    {loading ? "Loading emails..." : "No emails found"}
                  </td>
                </tr>
              ) : (
                emails.map((email) => (
                  <tr key={email.ID} className="border-t border-gray-100 hover:bg-gray-50">
                    <td className="px-6 py-4 font-medium text-gray-900">{email.Subject}</td>
                    <td className="px-6 py-4">
                      {email.Service ? (
                        <span className="inline-flex items-center gap-1 text-sm font-medium text-blue-700 bg-blue-50 px-2 py-1 rounded">
                          {email.Service.Name}
                        </span>
                      ) : (
                        <span className="text-gray-400 text-sm italic">None</span>
                      )}
                    </td>
                    <td className="px-6 py-4">
                      <div className="text-sm text-gray-600">F: {email.From}</div>
                      <div className="text-sm text-gray-600">T: {email.To}</div>
                    </td>
                    <td className="px-6 py-4">
                      <StatusBadge status={email.Status} />
                    </td>
                    <td className="px-6 py-4 text-sm text-gray-500">
                      {new Date(email.CreatedAt).toLocaleString()}
                    </td>
                    <td className="px-6 py-4">
                      <div className="flex gap-2">
                        <button 
                          onClick={() => resendEmail(email.ID)}
                          title="Resend"
                          className="p-2 text-blue-600 hover:bg-blue-50 rounded-lg"
                        >
                          <Send className="w-4 h-4" />
                        </button>
                        <button 
                          title="View Details"
                          className="p-2 text-gray-600 hover:bg-gray-50 rounded-lg"
                        >
                          <Eye className="w-4 h-4" />
                        </button>
                      </div>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
}

function StatusBadge({ status }: { status: string }) {
  switch (status) {
    case "Sent":
      return (
        <span className="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-xs font-medium bg-green-100 text-green-800">
          <Send className="w-3 h-3" /> Sent
        </span>
      );
    case "Failed":
      return (
        <span className="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-xs font-medium bg-red-100 text-red-800">
          <AlertCircle className="w-3 h-3" /> Failed
        </span>
      );
    default:
      return (
        <span className="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-xs font-medium bg-yellow-100 text-yellow-800">
          <RefreshCw className="w-3 h-3 animate-pulse" /> Pending
        </span>
      );
  }
}
