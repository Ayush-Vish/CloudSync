'use client';

import { useState } from 'react';

// Configuration
const MASTER_URL = 'http://localhost:8080'; // The Go Master Node
const CHUNK_SIZE = 1 * 1024 * 1024;        // 64MB

export default function UploadPage() {
    const [file, setFile] = useState<File | null>(null);
    const [status, setStatus] = useState<string>('idle'); // idle, initiating, uploading, success, error
    const [progress, setProgress] = useState<number>(0);
    const [logs, setLogs] = useState<string[]>([]);

    const addLog = (msg: string) => setLogs((prev) => [...prev, `[${new Date().toLocaleTimeString()}] ${msg}`]);

    const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
        if (e.target.files && e.target.files[0]) {
            setFile(e.target.files[0]);
            setStatus('idle');
            setLogs([]);
            setProgress(0);
        }
    };

    const handleUpload = async () => {
        if (!file) return;

        try {
            setStatus('initiating');
            addLog(`Starting upload for: ${file.name} (${(file.size / 1024 / 1024).toFixed(2)} MB)`);

            // 1. Calculate needed chunks
            const totalChunks = Math.ceil(file.size / CHUNK_SIZE);
            addLog(`Calculated ${totalChunks} chunks required.`);

            // 2. Ask Master for allocation (Initiate)
            const initRes = await fetch(`${MASTER_URL}/upload/initiate`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({
                    filename: file.name,
                    size: file.size,
                    // We tell the master how many agents we need
                    total_chunks: totalChunks
                }),
            });

            if (!initRes.ok) throw new Error(`Master rejected request: ${initRes.statusText}`);

            // console.log(await initRes.json(     ))
            const { file_id, chunks } = await initRes.json();
            addLog(`Master allocated FileID: ${file_id}`);
            // addLog(`Received assignment for ${chunks.length} chunks.`);

            setStatus('uploading');

            // 3. Process Uploads (Parallel)
            // "chunks" is the array returned by Master containing { chunk_index, primary_agent_http_addr, chunk_id, upload_token }

            let completedChunks = 0;

            const uploadPromises = chunks.map(async (chunkInfo: any) => {
                const index = chunkInfo.chunk_index;

                // A. Slice the file in memory (Virtual slice, low RAM usage)
                const start = index * CHUNK_SIZE;
                const end = Math.min(start + CHUNK_SIZE, file.size);
                const chunkBlob = file.slice(start, end);

                // B. Construct Target URL
                // If master sent full URL use it, otherwise construct it: http://<agent>/upload/<chunk_id>
                // Based on your proto, we likely have 'primary_agent_http_addr' and 'chunk_id'
                const targetUrl = `${chunkInfo.primary_agent_http_addr}/upload/${chunkInfo.chunk_id}`;

                addLog(`>> Uploading Chunk ${index} to ${chunkInfo.primary_agent_http_addr}...`);

                // C. Direct Upload to Agent
                const agentRes = await fetch(targetUrl, {
                    method: 'PUT',
                    body: chunkBlob,
                    headers: {
                        'X-Upload-Token': chunkInfo.upload_token
                        // If you implemented pipelining, add 'X-Replication-Targets' here
                    }
                });

                if (!agentRes.ok) throw new Error(`Agent failed for chunk ${index}`);

                // D. Update Progress
                completedChunks++;
                setProgress(Math.round((completedChunks / totalChunks) * 100));
                addLog(`✅ Chunk ${index} stored successfully.`);
            });

            // Wait for all parallel uploads to finish
            await Promise.all(uploadPromises);

            addLog("Finalizing upload with Master...");
            const completeRes = await fetch(`${MASTER_URL}/upload/complete`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ file_id: file_id }) // Use the ID from earlier
            });

            if (!completeRes.ok) throw new Error("Failed to finalize upload");
            // ------------------------------------

            setStatus('success');
            addLog('🎉 File upload complete and verified!');

        } catch (err: any) {
            console.error(err);
            setStatus('error');
            addLog(`❌ Error: ${err.message}`);
        }
    };

    return (
        <div className="min-h-screen bg-slate-900 text-slate-100 flex flex-col items-center justify-center p-4">
            <div className="max-w-2xl w-full bg-slate-800 rounded-xl shadow-2xl overflow-hidden border border-slate-700">

                {/* Header */}
                <div className="bg-slate-900/50 p-6 border-b border-slate-700">
                    <h1 className="text-2xl font-bold bg-gradient-to-r from-cyan-400 to-blue-500 bg-clip-text text-transparent">
                        ☁️ CloudSync Uploader
                    </h1>
                    <p className="text-slate-400 text-sm mt-1">Distributed Client-Side Chunking</p>
                </div>

                {/* Input Area */}
                <div className="p-8 space-y-6">
                    <div className="border-2 border-dashed border-slate-600 rounded-lg p-8 text-center hover:border-cyan-500 transition-colors">
                        <input
                            type="file"
                            onChange={handleFileChange}
                            className="block w-full text-sm text-slate-400
                file:mr-4 file:py-2 file:px-4
                file:rounded-full file:border-0
                file:text-sm file:font-semibold
                file:bg-cyan-500 file:text-white
                hover:file:bg-cyan-600 cursor-pointer"
                        />
                    </div>

                    {file && (
                        <div className="space-y-4">
                            <div className="flex justify-between text-sm">
                                <span className="font-mono">{file.name}</span>
                                <span className="text-slate-400">{(file.size / 1024 / 1024).toFixed(2)} MB</span>
                            </div>

                            {/* Progress Bar */}
                            <div className="w-full bg-slate-700 rounded-full h-2.5">
                                <div
                                    className="bg-cyan-500 h-2.5 rounded-full transition-all duration-300"
                                    style={{ width: `${progress}%` }}
                                ></div>
                            </div>

                            <button
                                onClick={handleUpload}
                                disabled={status === 'uploading' || status === 'success'}
                                className={`w-full py-3 rounded-lg font-bold transition-all
                  ${status === 'idle' ? 'bg-blue-600 hover:bg-blue-500 text-white' : ''}
                  ${status === 'uploading' ? 'bg-slate-600 text-slate-300 cursor-wait' : ''}
                  ${status === 'success' ? 'bg-green-600 text-white' : ''}
                  ${status === 'error' ? 'bg-red-600 text-white' : ''}
                `}
                            >
                                {status === 'idle' && 'Start Upload'}
                                {status === 'initiating' && 'Talking to Master...'}
                                {status === 'uploading' && `Uploading... ${progress}%`}
                                {status === 'success' && 'Upload Complete'}
                                {status === 'error' && 'Retry Upload'}
                            </button>
                        </div>
                    )}
                </div>

                {/* Logs Console */}
                <div className="bg-black/40 p-4 h-48 overflow-y-auto font-mono text-xs border-t border-slate-700">
                    {logs.length === 0 && <span className="text-slate-600">System logs will appear here...</span>}
                    {logs.map((log, i) => (
                        <div key={i} className="mb-1 text-slate-300 border-b border-white/5 pb-1">
                            {log}
                        </div>
                    ))}
                </div>
            </div>
        </div>
    );
}
