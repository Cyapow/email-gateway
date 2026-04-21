"use client";

import { useEffect, useState } from "react";
import { Shield, Plus, Trash2, Edit2, ArrowLeft, Check, X } from "lucide-react";
import Link from "next/link";
import { useAuth } from "@/context/AuthContext";

interface Service {
  ID: number;
  Name: string;
  Username: string;
  Password?: string;
  AllowedIPs: string;
  IsActive: boolean;
}

export default function ServicesPage() {
  const [services, setServices] = useState<Service[]>([]);
  const [loading, setLoading] = useState(true);
  const { token } = useAuth();
  const [showForm, setShowForm] = useState(false);
  const [editingId, setEditingId] = useState<number | null>(null);
  const [formData, setFormData] = useState({
    Name: "",
    Username: "",
    Password: "",
    AllowedIPs: "",
    IsActive: true,
  });

  const fetchServices = async () => {
    if (!token) return;
    try {
      const res = await fetch("http://localhost:8080/v1/services", {
        headers: { Authorization: `Bearer ${token}` },
      });
      const data = await res.json();
      setServices(data || []);
    } catch (err) {
      console.error("Failed to fetch services:", err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (token) {
      fetchServices();
    }
  }, [token]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    const url = editingId 
      ? `http://localhost:8080/v1/services/${editingId}`
      : "http://localhost:8080/v1/services";
    const method = editingId ? "PUT" : "POST";

    try {
      const res = await fetch(url, {
        method,
        headers: { 
          "Content-Type": "application/json",
          Authorization: `Bearer ${token}`,
        },
        body: JSON.stringify(formData),
      });
      if (!res.ok) {
          const errorData = await res.json();
          alert(`Error: ${errorData.error || 'Failed to save'}`);
          return;
      }
      fetchServices();
      setShowForm(false);
      setEditingId(null);
      setFormData({ Name: "", Username: "", Password: "", AllowedIPs: "", IsActive: true });
    } catch (err) {
      console.error("Failed to save service:", err);
      alert("Failed to save service");
    }
  };

  const deleteService = async (id: number) => {
    if (!confirm("Are you sure you want to delete this service?")) return;
    try {
      await fetch(`http://localhost:8080/v1/services/${id}`, { 
        method: "DELETE",
        headers: { Authorization: `Bearer ${token}` }
      });
      fetchServices();
    } catch (err) {
      console.error("Failed to delete service:", err);
    }
  };

  const startEdit = (service: Service) => {
    setEditingId(service.ID);
    setFormData({
      Name: service.Name,
      Username: service.Username,
      Password: "", // Don't show hashed password
      AllowedIPs: service.AllowedIPs,
      IsActive: service.IsActive,
    });
    setShowForm(true);
  };

  return (
    <div className="min-h-screen bg-gray-50 p-8">
      <div className="max-w-6xl mx-auto">
        <header className="flex justify-between items-center mb-8">
          <div className="flex items-center gap-4">
            <Link href="/" className="p-2 hover:bg-white rounded-lg border border-transparent hover:border-gray-200 transition-all">
              <ArrowLeft className="w-5 h-5 text-gray-600" />
            </Link>
            <div>
              <h1 className="text-3xl font-bold text-gray-900">Manage Services</h1>
              <p className="text-gray-500">Configure SMTP credentials and IP restrictions</p>
            </div>
          </div>
          <button 
            onClick={() => {
              setShowForm(true);
              setEditingId(null);
              setFormData({ Name: "", Username: "", Password: "", AllowedIPs: "", IsActive: true });
            }}
            className="flex items-center gap-2 bg-blue-600 text-white px-4 py-2 rounded-lg shadow-sm hover:bg-blue-700 transition-colors"
          >
            <Plus className="w-4 h-4" />
            Add Service
          </button>
        </header>

        {showForm && (
          <div className="bg-white rounded-xl shadow-md border border-gray-200 p-6 mb-8">
            <h2 className="text-xl font-semibold mb-4">{editingId ? 'Edit Service' : 'Add New Service'}</h2>
            <form onSubmit={handleSubmit} className="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div>
                <label htmlFor="serviceName" className="block text-sm font-medium text-gray-700 mb-1">Service Name</label>
                <input 
                  id="serviceName"
                  type="text" 
                  required
                  className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none"
                  value={formData.Name}
                  onChange={e => setFormData({...formData, Name: e.target.value})}
                  placeholder="e.g. My Website"
                />
              </div>
              <div>
                <label htmlFor="smtpUsername" className="block text-sm font-medium text-gray-700 mb-1">SMTP Username</label>
                <input 
                  id="smtpUsername"
                  type="text" 
                  required
                  className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none"
                  value={formData.Username}
                  onChange={e => setFormData({...formData, Username: e.target.value})}
                  placeholder="unique_username"
                />
              </div>
              <div>
                <label htmlFor="smtpPassword" className="block text-sm font-medium text-gray-700 mb-1">SMTP Password {editingId && '(leave blank to keep current)'}</label>
                <input 
                  id="smtpPassword"
                  type="password" 
                  required={!editingId}
                  className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none"
                  value={formData.Password}
                  onChange={e => setFormData({...formData, Password: e.target.value})}
                />
              </div>
              <div>
                <label htmlFor="allowedIPs" className="block text-sm font-medium text-gray-700 mb-1">Allowed IPs (comma separated or CIDR)</label>
                <input 
                  id="allowedIPs"
                  type="text" 
                  className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none"
                  value={formData.AllowedIPs}
                  onChange={e => setFormData({...formData, AllowedIPs: e.target.value})}
                  placeholder="127.0.0.1, 192.168.1.0/24"
                />
              </div>
              <div className="flex items-center gap-2 mt-2">
                <input 
                  type="checkbox"
                  id="isActive"
                  checked={formData.IsActive}
                  onChange={e => setFormData({...formData, IsActive: e.target.checked})}
                />
                <label htmlFor="isActive" className="text-sm font-medium text-gray-700">Active</label>
              </div>
              <div className="md:col-span-2 flex justify-end gap-2 mt-4">
                <button 
                  type="button"
                  onClick={() => setShowForm(false)}
                  className="px-4 py-2 text-gray-600 hover:bg-gray-100 rounded-lg"
                >
                  Cancel
                </button>
                <button 
                  type="submit"
                  className="px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700"
                >
                  {editingId ? 'Update' : 'Create'} Service
                </button>
              </div>
            </form>
          </div>
        )}

        <div className="bg-white rounded-xl shadow-sm border border-gray-200 overflow-hidden">
          <table className="w-full text-left border-collapse">
            <thead>
              <tr className="bg-gray-50 border-bottom border-gray-200">
                <th className="px-6 py-4 font-semibold text-gray-700">Name</th>
                <th className="px-6 py-4 font-semibold text-gray-700">Username</th>
                <th className="px-6 py-4 font-semibold text-gray-700">Allowed IPs</th>
                <th className="px-6 py-4 font-semibold text-gray-700">Status</th>
                <th className="px-6 py-4 font-semibold text-gray-700">Actions</th>
              </tr>
            </thead>
            <tbody>
              {services.length === 0 ? (
                <tr>
                  <td colSpan={5} className="px-6 py-12 text-center text-gray-500">
                    {loading ? "Loading services..." : "No services configured"}
                  </td>
                </tr>
              ) : (
                services.map((service) => (
                  <tr key={service.ID} className="border-t border-gray-100 hover:bg-gray-50">
                    <td className="px-6 py-4 font-medium text-gray-900">{service.Name}</td>
                    <td className="px-6 py-4 text-sm text-gray-600 font-mono">{service.Username}</td>
                    <td className="px-6 py-4">
                      {service.AllowedIPs ? (
                        <div className="flex flex-wrap gap-1">
                          {service.AllowedIPs.split(',').map(ip => (
                            <span key={ip} className="text-xs bg-gray-100 text-gray-600 px-2 py-0.5 rounded">
                              {ip.trim()}
                            </span>
                          ))}
                        </div>
                      ) : (
                        <span className="text-gray-400 text-xs italic">Any IP allowed</span>
                      )}
                    </td>
                    <td className="px-6 py-4">
                      {service.IsActive ? (
                        <span className="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-xs font-medium bg-green-100 text-green-800">
                          <Check className="w-3 h-3" /> Active
                        </span>
                      ) : (
                        <span className="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-xs font-medium bg-red-100 text-red-800">
                          <X className="w-3 h-3" /> Inactive
                        </span>
                      )}
                    </td>
                    <td className="px-6 py-4">
                      <div className="flex gap-2">
                        <button 
                          onClick={() => startEdit(service)}
                          className="p-2 text-blue-600 hover:bg-blue-50 rounded-lg"
                        >
                          <Edit2 className="w-4 h-4" />
                        </button>
                        <button 
                          onClick={() => deleteService(service.ID)}
                          className="p-2 text-red-600 hover:bg-red-50 rounded-lg"
                        >
                          <Trash2 className="w-4 h-4" />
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
