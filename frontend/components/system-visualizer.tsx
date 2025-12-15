"use client";
import { useEffect, useState, useRef } from "react";
import ForceGraph2D from "react-force-graph-2d";

export default function SystemVisualizer() {
    const [data, setData] = useState({ nodes: [], links: [] });
    const [stats, setStats] = useState({ files: 0, chunks: 0, agents: 0 });
    const [isConnected, setIsConnected] = useState(false);
    const [selectedNode, setSelectedNode] = useState(null);
    const graphRef = useRef();

    useEffect(() => {
        const fetchData = async () => {
            try {
                const res = await fetch("http://localhost:8080/debug/topology");
                const graphData = await res.json();
                setData(graphData);
                setIsConnected(true);

                // Calculate stats
                const fileCount = graphData.nodes.filter(n => n.group === "file").length;
                const chunkCount = graphData.nodes.filter(n => n.group === "chunk").length;
                const agentCount = graphData.nodes.filter(n => n.group === "agent").length;
                setStats({ files: fileCount, chunks: chunkCount, agents: agentCount });
            } catch (err) {
                console.error("Failed to fetch topology", err);
                setIsConnected(false);
            }
        };

        fetchData();

    }, []);

    const handleNodeClick = (node: any) => {
        setSelectedNode(node);
    };

    const getNodeColor = (node) => {
        if (node.group === "file") return "#3b82f6";
        if (node.group === "chunk") return "#10b981";
        if (node.group === "agent") return "#f59e0b";
        return "#fff";
    };

    const getNodeSize = (node) => {
        if (node.group === "agent") return 8;
        if (node.group === "file") return 6;
        return 4;
    };

    return (
        <div className="w-full h-screen bg-gradient-to-br from-slate-900 via-slate-800 to-slate-900 relative overflow-hidden">
            {/* Animated background grid */}
            <div className="absolute inset-0 opacity-10">
                <div className="absolute inset-0" style={{
                    backgroundImage: `
            linear-gradient(rgba(59, 130, 246, 0.3) 1px, transparent 1px),
            linear-gradient(90deg, rgba(59, 130, 246, 0.3) 1px, transparent 1px)
          `,
                    backgroundSize: '50px 50px'
                }} />
            </div>

            {/* Header */}
            <div className="absolute top-0 left-0 right-0 z-10 bg-gradient-to-b from-slate-900/95 to-transparent backdrop-blur-sm border-b border-slate-700/50">
                <div className="px-6 py-4">
                    <div className="flex items-center justify-between">
                        <div>
                            <h1 className="text-2xl font-bold text-white flex items-center gap-3">
                                <div className="w-3 h-3 rounded-full bg-gradient-to-r from-blue-500 to-cyan-500 animate-pulse" />
                                Distributed System Topology
                            </h1>
                            <p className="text-slate-400 text-sm mt-1">Real-time visualization of files, chunks, and agents</p>
                        </div>
                        <div className="flex items-center gap-2">
                            <div className={`w-2 h-2 rounded-full ${isConnected ? 'bg-green-500' : 'bg-red-500'} animate-pulse`} />
                            <span className="text-sm text-slate-400">
                                {isConnected ? 'Connected' : 'Disconnected'}
                            </span>
                        </div>
                    </div>
                </div>
            </div>

            {/* Stats Bar */}
            <div className="absolute top-24 left-6 z-10 flex gap-3">
                <div className="bg-slate-800/80 backdrop-blur-md border border-slate-700/50 rounded-xl px-4 py-3 shadow-xl">
                    <div className="flex items-center gap-3">
                        <div className="w-10 h-10 rounded-lg bg-blue-500/20 flex items-center justify-center">
                            <div className="w-5 h-5 rounded bg-blue-500" />
                        </div>
                        <div>
                            <p className="text-2xl font-bold text-white">{stats.files}</p>
                            <p className="text-xs text-slate-400">Files</p>
                        </div>
                    </div>
                </div>

                <div className="bg-slate-800/80 backdrop-blur-md border border-slate-700/50 rounded-xl px-4 py-3 shadow-xl">
                    <div className="flex items-center gap-3">
                        <div className="w-10 h-10 rounded-lg bg-green-500/20 flex items-center justify-center">
                            <div className="w-5 h-5 rounded bg-green-500" />
                        </div>
                        <div>
                            <p className="text-2xl font-bold text-white">{stats.chunks}</p>
                            <p className="text-xs text-slate-400">Chunks</p>
                        </div>
                    </div>
                </div>

                <div className="bg-slate-800/80 backdrop-blur-md border border-slate-700/50 rounded-xl px-4 py-3 shadow-xl">
                    <div className="flex items-center gap-3">
                        <div className="w-10 h-10 rounded-lg bg-amber-500/20 flex items-center justify-center">
                            <div className="w-5 h-5 rounded bg-amber-500" />
                        </div>
                        <div>
                            <p className="text-2xl font-bold text-white">{stats.agents}</p>
                            <p className="text-xs text-slate-400">Agents</p>
                        </div>
                    </div>
                </div>
            </div>

            {/* Legend */}
            <div className="absolute top-24 right-6 z-10 bg-slate-800/80 backdrop-blur-md border border-slate-700/50 rounded-xl px-4 py-3 shadow-xl">
                <h3 className="text-sm font-semibold text-white mb-3">Legend</h3>
                <div className="space-y-2">
                    <div className="flex items-center gap-2">
                        <div className="w-4 h-4 rounded-full bg-blue-500" />
                        <span className="text-xs text-slate-300">Files</span>
                    </div>
                    <div className="flex items-center gap-2">
                        <div className="w-4 h-4 rounded-full bg-green-500" />
                        <span className="text-xs text-slate-300">Chunks</span>
                    </div>
                    <div className="flex items-center gap-2">
                        <div className="w-4 h-4 rounded-full bg-amber-500" />
                        <span className="text-xs text-slate-300">Agents</span>
                    </div>
                </div>
            </div>

            {/* Node Details Panel */}
            {selectedNode && (
                <div className="absolute bottom-6 left-6 z-10 bg-slate-800/95 backdrop-blur-md border border-slate-700/50 rounded-xl px-5 py-4 shadow-2xl w-80">
                    <div className="flex items-start justify-between mb-3">
                        <h3 className="text-sm font-semibold text-white">Node Details</h3>
                        <button
                            onClick={() => setSelectedNode(null)}
                            className="text-slate-400 hover:text-white transition-colors"
                        >
                            ✕
                        </button>
                    </div>
                    <div className="space-y-2">
                        <div className="flex items-center gap-2">
                            <div className={`w-3 h-3 rounded-full`} style={{ backgroundColor: getNodeColor(selectedNode) }} />
                            <span className="text-xs text-slate-400">Type:</span>
                            <span className="text-sm text-white capitalize">{selectedNode.group}</span>
                        </div>
                        <div>
                            <span className="text-xs text-slate-400">Label:</span>
                            <p className="text-sm text-white mt-1 font-mono">{selectedNode.label}</p>
                        </div>
                        <div>
                            <span className="text-xs text-slate-400">ID:</span>
                            <p className="text-sm text-white mt-1 font-mono break-all">{selectedNode.id}</p>
                        </div>
                    </div>
                </div>
            )}

            {/* Graph */}
            <ForceGraph2D
                ref={graphRef}
                graphData={data}
                width={window.innerWidth}
                height={window.innerHeight}
                backgroundColor="rgba(0,0,0,0)"
                nodeRelSize={getNodeSize}
                nodeColor={getNodeColor}
                linkColor={() => "rgba(148, 163, 184, 0.2)"}
                linkWidth={1.5}
                linkDirectionalParticles={2}
                linkDirectionalParticleWidth={2}
                linkDirectionalParticleSpeed={0.005}
                onNodeClick={handleNodeClick}
                nodeCanvasObject={(node, ctx, globalScale) => {
                    const label = node.label;
                    const fontSize = 10 / globalScale;
                    const nodeSize = getNodeSize(node);

                    // Draw glow effect for selected node
                    if (selectedNode && selectedNode.id === node.id) {
                        ctx.beginPath();
                        ctx.arc(node.x, node.y, nodeSize * 2, 0, 2 * Math.PI);
                        const gradient = ctx.createRadialGradient(node.x, node.y, 0, node.x, node.y, nodeSize * 2);
                        gradient.addColorStop(0, getNodeColor(node) + '40');
                        gradient.addColorStop(1, 'transparent');
                        ctx.fillStyle = gradient;
                        ctx.fill();
                    }

                    // Draw node circle
                    ctx.fillStyle = getNodeColor(node);
                    ctx.beginPath();
                    ctx.arc(node.x, node.y, nodeSize, 0, 2 * Math.PI);
                    ctx.fill();

                    // Draw node border
                    ctx.strokeStyle = 'rgba(255, 255, 255, 0.3)';
                    ctx.lineWidth = 0.5;
                    ctx.stroke();

                    // Draw label
                    ctx.font = `${fontSize}px Inter, sans-serif`;
                    ctx.textAlign = 'center';
                    ctx.textBaseline = 'middle';
                    ctx.fillStyle = 'rgba(255, 255, 255, 0.9)';
                    ctx.fillText(label, node.x, node.y + nodeSize + 8);
                }}
                cooldownTime={3000}
                d3VelocityDecay={0.3}
            />
        </div>
    );
}
