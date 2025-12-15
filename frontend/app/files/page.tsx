'use client';

import { useEffect, useState } from 'react';
import Link from 'next/link';
import SystemVisualizer from '@/components/system-visualizer';

// Configuration
const MASTER_URL = 'http://localhost:8080';

interface FileNode {
    ID: string;
    Name: string;
    Size: number;
    Status: string;
    CreatedAt: string;
}

export default function Dashboard() {
    const [files, setFiles] = useState<FileNode[]>([]);
    const [loading, setLoading] = useState(true);

    // Fetch files on load
    useEffect(() => {
        fetchFiles();
    }, []);

    const fetchFiles = async () => {
        try {
            const res = await fetch(`${MASTER_URL}/files`);
            const data = await res.json();
            // Sort by newest first
            const sorted = (data.files || []).sort((a: any, b: any) =>
                new Date(b.CreatedAt).getTime() - new Date(a.CreatedAt).getTime()
            );
            setFiles(sorted);
        } catch (err) {
            console.error("Failed to fetch files:", err);
        } finally {
            setLoading(false);
        }
    };

    const formatSize = (bytes: number) => {
        if (bytes === 0) return '0 B';
        const k = 1024;
        const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
        const i = Math.floor(Math.log(bytes) / Math.log(k));
        return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
    };

    const formatDate = (dateStr: string) => {
        return new Date(dateStr).toLocaleString();
    };
    const handleDownload = async (file: FileNode) => {
        try {
            console.log(`Requesting download manifest for ${file.Name}...`);

            // 1. Get the Manifest
            const res = await fetch(`${MASTER_URL}/files/${file.ID}/download`);
            if (!res.ok) throw new Error("Could not get download info");

            const manifest = await res.json();
            console.log(`Found ${manifest.chunks.length} chunks. Downloading...`);

            // 2. Download ALL chunks in parallel
            // We use ArrayBuffer to handle binary data
            const chunkPromises = manifest.chunks.map(async (chunk: any) => {
                const chunkRes = await fetch(chunk.download_url);
                if (!chunkRes.ok) throw new Error(`Failed to download chunk ${chunk.chunk_index}`);
                return {
                    index: chunk.chunk_index,
                    data: await chunkRes.arrayBuffer()
                };
            });

            const chunks = await Promise.all(chunkPromises);

            // 3. Sort chunks (Critical! Network requests finish in random order)
            chunks.sort((a, b) => a.index - b.index);

            // 4. Stitch (Reassemble)
            const blob = new Blob(chunks.map(c => c.data));

            // 5. Trigger Browser Download
            const url = window.URL.createObjectURL(blob);
            const a = document.createElement('a');
            a.href = url;
            a.download = file.Name; // Original filename
            document.body.appendChild(a);
            a.click();
            window.URL.revokeObjectURL(url);
            document.body.removeChild(a);

            console.log(`✅ Downloaded ${file.Name}`);

        } catch (err: any) {
            console.error(err);
            alert(`Download failed: ${err.message}`);
        }
    };
    const handleDelete = async (fileID: string) => {
        if (!confirm("Are you sure? This cannot be undone.")) return;

        try {
            // 1. Call API
            const res = await fetch(`${MASTER_URL}/files/${fileID}`, {
                method: 'DELETE',
            });

            if (!res.ok) throw new Error("Delete failed");

            // 2. Optimistic UI Update (Remove from list immediately)
            setFiles(prev => prev.filter(f => f.ID !== fileID));

        } catch (err: any) {
            alert(`Error: ${err.message}`);
        }
    };
    return (
        <div className="min-h-screen bg-slate-900 text-slate-100 p-8">
            <SystemVisualizer />
            <div className="max-w-6xl mx-auto">

                {/* Header */}
                <div className="flex justify-between items-center mb-8">
                    <div>
                        <h1 className="text-3xl font-bold bg-gradient-to-r from-cyan-400 to-blue-500 bg-clip-text text-transparent">
                            ☁️ CloudSync Dashboard
                        </h1>
                        <p className="text-slate-400 mt-1">Distributed File System Explorer</p>
                    </div>
                    <Link
                        href="/upload"
                        className="bg-blue-600 hover:bg-blue-500 text-white px-6 py-2 rounded-lg font-semibold transition-all shadow-lg shadow-blue-900/20"
                    >
                        + Upload New File
                    </Link>
                </div>

                {/* File List */}
                <div className="bg-slate-800 rounded-xl border border-slate-700 overflow-hidden shadow-2xl">
                    <div className="grid grid-cols-12 gap-4 p-4 border-b border-slate-700 bg-slate-800/50 text-slate-400 text-sm font-semibold uppercase tracking-wider">
                        <div className="col-span-5">Filename</div>
                        <div className="col-span-2">Size</div>
                        <div className="col-span-2">Status</div>
                        <div className="col-span-3 text-right">Uploaded At</div>
                    </div>

                    {loading ? (
                        <div className="p-12 text-center text-slate-500 animate-pulse">Loading file system metadata...</div>
                    ) : files.length === 0 ? (
                        <div className="p-12 text-center text-slate-500">
                            No files found. Start by uploading one!
                        </div>
                    ) : (
                        <div className="divide-y divide-slate-700/50">
                            {files.map((file) => (
                                <div key={file.ID} className="grid grid-cols-12 gap-4 p-4 items-center hover:bg-slate-700/30 transition-colors group">
                                    <div className="col-span-5 font-medium text-cyan-50 flex items-center gap-3">
                                        <span className="text-2xl">📄</span>
                                        {file.Name}
                                    </div>
                                    <div className="col-span-2 text-slate-400 font-mono text-sm">
                                        {formatSize(file.Size)}
                                    </div>
                                    <div className="col-span-2">
                                        <span className={`px-2 py-1 rounded-full text-xs font-bold border ${file.Status === 'Available'
                                            ? 'bg-green-500/10 text-green-400 border-green-500/20'
                                            : 'bg-yellow-500/10 text-yellow-400 border-yellow-500/20'
                                            }`}>
                                            {file.Status}
                                        </span>
                                    </div>
                                    <div className="col-span-3 text-right text-slate-500 text-sm group-hover:text-slate-400 transition-colors">
                                        {formatDate(file.CreatedAt)}
                                    </div>
                                    <button
                                        onClick={() => handleDownload(file)}
                                        className="text-cyan-400 hover:text-cyan-300 font-bold"
                                    >
                                        ⬇ Download
                                    </button>
                                    <button
                                        onClick={() => handleDelete(file.ID)}
                                        className="text-red-400 hover:text-red-300 font-bold"
                                    >
                                        🗑 Delete
                                    </button>
                                </div>
                            ))}
                        </div>
                    )}
                </div>
            </div>
        </div>
    );
}
