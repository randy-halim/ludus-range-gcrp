import React, { useState, useEffect } from 'react';
import axios from 'axios';
import { Activity, Thermometer, Droplets, Box, ShieldAlert, Layout, Eye, EyeOff, Sun, Moon } from 'lucide-react';
import { motion, AnimatePresence } from 'framer-motion';

// Default for local development
const DEFAULT_API_URL = 'http://localhost:8080/api/v1/factory/status';

const Dashboard = () => {
  const [data, setData] = useState(null);
  const [error, setError] = useState(null);
  const [isFullscreen, setIsFullscreen] = useState(false);
  const [isVisualMode, setIsVisualMode] = useState(true);
  const [isLightMode, setIsLightMode] = useState(false);
  const [apiUrl, setApiUrl] = useState(DEFAULT_API_URL);

  useEffect(() => {
    const fetchConfig = async () => {
      try {
        const res = await axios.get('/config.json');
        if (res.data && res.data.overseer_url) {
          setApiUrl(res.data.overseer_url);
        }
      } catch (err) {
        console.warn("Could not load config.json, using default API URL", err);
      }
    };
    fetchConfig();
  }, []);

  useEffect(() => {
    const poll = async () => {
      try {
        const res = await axios.get(apiUrl);
        setData(res.data);
        setError(null);
      } catch (err) {
        setError("OFFLINE: NO CONNECTION TO OVERSEER");
      }
    };

    poll();
    const interval = setInterval(poll, 1000);
    return () => clearInterval(interval);
  }, [apiUrl]);

  if (error) {
    return (
      <div className={`h-screen w-screen flex flex-col items-center justify-center font-mono scanlines ${isLightMode ? 'light bg-[#fdf4ff]' : 'bg-black'} text-red-500`}>
        <ShieldAlert size={100} className="animate-pulse mb-8" />
        <h1 className="text-4xl mb-4 italic uppercase font-black">CRITICAL SYSTEM ERROR</h1>
        <p className="text-xl tracking-widest uppercase">{error}</p>
        <div className="mt-8 border-t border-red-500 pt-4 animate-bounce font-bold tracking-widest">
          RETRYING CONNECTION...
        </div>
      </div>
    );
  }

  const processes = data?.processes || {};
  // Define explicit order for the flow
  const processKeys = ['river', 'vat', 'shaper'];

  return (
    <div className={`min-h-screen w-full relative overflow-hidden flex flex-col ${isFullscreen ? 'p-4' : 'p-8'} scanlines ${isLightMode ? 'light' : ''}`}>
      <div className="vapor-grid" />

      {/* Header Area */}
      <header className="flex justify-between items-end mb-8 border-b-4 border-fuchsia-500 pb-4 relative z-10 transition-colors">
        <div>
          <h1 className="text-6xl font-black italic text-fuchsia-500 tracking-tighter drop-shadow-[0_5px_0_#00ffff]">
            WONKAVISION O.O.B.
          </h1>
          <p className="text-cyan-400 font-mono text-sm mt-2 uppercase tracking-[0.5em] font-bold">
            INDUSTRIAL CONTROL & MONITORING // VER 20.03
          </p>
        </div>
        <div className="flex gap-4">
          <button
            onClick={() => setIsLightMode(!isLightMode)}
            className="glossy-button px-4 py-2 font-bold flex items-center gap-2 uppercase text-[10px]"
            title="Toggle Light/Dark Mode"
          >
            {isLightMode ? <Moon size={14} /> : <Sun size={14} />}
            {isLightMode ? 'Night Mode' : 'Day Mode'}
          </button>
          <button
            onClick={() => setIsVisualMode(!isVisualMode)}
            className="glossy-button px-4 py-2 font-bold flex items-center gap-2 uppercase text-[10px]"
          >
            {isVisualMode ? <EyeOff size={14} /> : <Eye size={14} />}
            {isVisualMode ? 'Data View' : 'Visual View'}
          </button>
          <button
            onClick={() => setIsFullscreen(!isFullscreen)}
            className="glossy-button px-6 py-3 font-bold flex items-center gap-2 uppercase text-xs"
          >
            <Layout size={18} />
            {isFullscreen ? 'Normal Mode' : 'Projection Mode'}
          </button>
          <div className={`bg-black/80 border-2 ${isLightMode ? 'border-fuchsia-500 text-fuchsia-500' : 'border-cyan-400 text-cyan-400'} p-2 font-mono text-[10px] text-right font-bold leading-tight transition-all`}>
            T-STAMP: {data?.updated_at ? new Date(data.updated_at).toLocaleTimeString() : 'N/A'}<br />
            STATUS: <span className="text-green-500">OPERATIONAL</span>
          </div>
        </div>
      </header>

      {/* Main Board - Explicit Flow Order */}
      <main className="flex-1 overflow-hidden">
        <div className="grid grid-cols-1 md:grid-cols-3 gap-8 h-full">
          <AnimatePresence mode="popLayout">
            {processKeys.map((id) => {
              const proc = processes[id];
              if (!proc) return null;
              return (
                <ProcessCard
                  key={id}
                  id={id}
                  proc={proc}
                  isBig={isFullscreen}
                  isVisual={isVisualMode}
                  isLight={isLightMode}
                />
              );
            })}
          </AnimatePresence>
        </div>
      </main>
    </div>
  );
};

const ProcessCard = ({ id, proc, isBig, isVisual, isLight }) => {
  const getStatusColor = (status) => {
    switch (status) {
      case 'WARNING': return 'border-yellow-400 text-yellow-500 drop-shadow-[0_0_10px_rgba(250,204,21,0.5)]';
      case 'CRITICAL':
      case 'FAILED': return 'border-red-500 text-red-500 animate-pulse drop-shadow-[0_0_15px_rgba(239,68,68,0.8)]';
      default: return isLight ? 'text-[#7000ff]' : 'text-cyan-400';
    }
  };

  return (
    <motion.div
      layout
      initial={{ opacity: 0, scale: 0.9 }}
      animate={{ opacity: 1, scale: 1 }}
      className={`wonka-card p-6 flex flex-col h-full overflow-hidden ${getStatusColor(proc.status)}`}
    >
      <div className={`flex justify-between items-start mb-6 border-b ${isLight ? 'border-fuchsia-500/20' : 'border-white/10'} pb-4`}>
        <div>
          <h2 className={`font-black italic uppercase tracking-tighter ${isBig ? 'text-5xl' : 'text-2xl'}`}>
            {proc.name}
          </h2>
          <span className="text-[10px] font-mono tracking-widest opacity-70">UNIT: {id.toUpperCase()}</span>
        </div>
        <StatusLamp status={proc.status} />
      </div>

      <div className="flex-1 flex flex-col gap-6 overflow-hidden">
        <AnimatePresence mode="wait">
          {isVisual ? (
            <ProcessVisualizer key="visual" id={id} telemetry={proc.telemetry} isBig={isBig} isLight={isLight} />
          ) : (
            <ProcessDataView key="data" telemetry={proc.telemetry} isBig={isBig} isLight={isLight} />
          )}
        </AnimatePresence>
      </div>

      <div className={`mt-6 pt-4 border-t ${isLight ? 'border-fuchsia-500/20' : 'border-white/10'} font-mono text-[10px] uppercase italic transition-colors`}>
        <div className="flex justify-between">
          <span className="truncate mr-2 font-bold">{proc.message}</span>
          <span className="animate-pulse shrink-0 font-bold">● LIVE_FEED</span>
        </div>
      </div>
    </motion.div>
  );
};

const StatusLamp = ({ status }) => {
  const getLampColor = () => {
    switch (status) {
      case 'WARNING': return 'bg-yellow-400 shadow-[0_0_10px_#facc15]';
      case 'CRITICAL':
      case 'FAILED': return 'bg-red-500 shadow-[0_0_15px_#ef4444] animate-ping';
      default: return 'bg-green-500 shadow-[0_0_8px_#22c55e]';
    }
  };
  return <div className={`w-5 h-5 rounded-full border-2 border-white/20 ${getLampColor()}`} />;
};

const ProcessDataView = ({ telemetry, isBig, isLight }) => (
  <motion.div
    initial={{ opacity: 0, x: -20 }}
    animate={{ opacity: 1, x: 0 }}
    exit={{ opacity: 0, x: 20 }}
    className="space-y-4"
  >
    {Object.entries(telemetry || {}).map(([key, val]) => (
      <div key={key} className={`p-4 border ${isLight ? 'bg-white/60 border-fuchsia-100' : 'bg-black/60 border-fuchsia-500/30'}`}>
        <div className={`flex justify-between text-[11px] font-mono uppercase mb-1 opacity-60 font-black`}>
          <span>{key.replace('_', ' ')}</span>
          <span>SENS_OK</span>
        </div>
        <div className="flex items-end gap-2">
          <span className={`font-black tracking-tighter ${isBig ? 'text-8xl' : 'text-5xl'} transition-all`}>
            {typeof val === 'number' ? val.toFixed(1) : val}
          </span>
          <span className="text-xs font-mono opacity-50 mb-2 font-black">
            {key === 'temperature' ? 'DEGREES' : 'UNITS'}
          </span>
        </div>
      </div>
    ))}
  </motion.div>
);

const ProcessVisualizer = ({ id, telemetry, isBig, isLight }) => {
  const level = telemetry?.level || 0;
  return (
    <motion.div
      initial={{ opacity: 0, scale: 0.95 }}
      animate={{ opacity: 1, scale: 1 }}
      exit={{ opacity: 0, scale: 0.95 }}
      className="flex-1 flex flex-col items-center justify-center p-4"
    >
      <div className={`w-full ${isBig ? 'scale-125' : ''} transition-transform flex flex-col items-center justify-center`}>
        {id === 'river' && <RiverVisual level={level} isLight={isLight} />}
        {id === 'vat' && <VatVisual level={level} temp={telemetry?.temperature || 0} isLight={isLight} />}
        {id === 'shaper' && <ShaperVisual level={level} aeration={telemetry?.aeration || 0} isLight={isLight} />}
      </div>
    </motion.div>
  );
};

const RiverVisual = ({ level, isLight }) => (
  <div className={`w-full h-64 border-2 ${isLight ? 'border-fuchsia-500' : 'border-cyan-400'} relative overflow-hidden bg-black/10 transition-colors`}>
    <motion.div
      className={`absolute bottom-0 w-full ${isLight ? 'bg-fuchsia-500' : 'bg-cyan-500'}`}
      initial={{ height: 0 }}
      animate={{ height: `${level}%` }}
      transition={{ type: 'spring', stiffness: 30 }}
    >
      <div className="absolute top-0 w-full h-8 -translate-y-4 overflow-hidden">
        <motion.div
          className="flex"
          animate={{ x: [0, -100] }}
          transition={{ duration: 2, repeat: Infinity, ease: "linear" }}
        >
          {[...Array(4)].map((_, i) => (
            <svg key={i} className={`shrink-0 w-[100px] h-8 ${isLight ? 'fill-fuchsia-400' : 'fill-cyan-400'}`} viewBox="0 0 100 20">
              <path d="M0 10 Q 25 0, 50 10 T 100 10 V 20 H 0 Z" />
            </svg>
          ))}
        </motion.div>
      </div>
    </motion.div>
    <div className="absolute inset-x-0 bottom-2 text-center text-[11px] font-mono text-white mix-blend-difference font-black tracking-widest">
      INTAKE: {level.toFixed(1)}%
    </div>
  </div>
);

const VatVisual = ({ level, temp, isLight }) => {
  const steamCount = Math.floor(temp / 20);
  return (
    <div className="w-full h-64 flex flex-col items-center relative gap-2">
      {/* Steam Particles */}
      <div className="h-12 w-full relative">
        {[...Array(steamCount)].map((_, i) => (
          <motion.div
            key={i}
            className={`absolute bottom-0 w-2 h-2 ${isLight ? 'bg-fuchsia-400/40' : 'bg-white/40'} rounded-full blur-[2px]`}
            animate={{ y: -40, x: (i - 2) * 10, opacity: [0, 1, 0] }}
            transition={{ duration: 1.5, repeat: Infinity, delay: i * 0.3 }}
            style={{ left: '50%' }}
          />
        ))}
      </div>
      {/* The Tank */}
      <div className={`w-36 h-44 border-4 ${isLight ? 'border-fuchsia-500/30' : 'border-white/20'} rounded-b-3xl relative overflow-hidden bg-white/5`}>
        <motion.div
          className="absolute bottom-0 w-full bg-[#3d1a00] shadow-[0_0_20px_rgba(61,26,0,0.8)]"
          animate={{ height: `${level}%` }}
          transition={{ type: 'spring', stiffness: 20 }}
        />
      </div>
      <div className="mt-2 font-mono text-xs font-black tracking-widest text-center">
        HEAT: <span className={temp > 80 ? 'text-red-500 underline' : isLight ? 'text-[#7000ff]' : 'text-cyan-400'}>{temp.toFixed(1)}°C</span>
      </div>
    </div>
  );
};

const ShaperVisual = ({ level, aeration, isLight }) => (
  <div className="w-full h-64 flex flex-col items-center justify-between py-2">
    {/* Aeration Indicator */}
    <div className="relative">
      <motion.div
        className={`w-20 h-20 border-4 border-dashed ${isLight ? 'border-fuchsia-500' : 'border-cyan-400'} rounded-full flex items-center justify-center p-2`}
        animate={{ rotate: 360 }}
        transition={{ duration: Math.max(0.4, 6 - (aeration / 15)), repeat: Infinity, ease: 'linear' }}
      >
        <div className={`w-full h-1.5 ${isLight ? 'bg-fuchsia-500' : 'bg-cyan-400'} rounded`} />
      </motion.div>
      <div className="absolute -bottom-4 w-full text-center text-[10px] font-mono font-black tracking-widest">
        AER: {aeration.toFixed(0)}%
      </div>
    </div>

    {/* Conveyor Belt */}
    <div className={`w-full h-16 ${isLight ? 'bg-fuchsia-50 border-y-2 border-fuchsia-200' : 'bg-gray-900 border-y-2 border-white/10'} relative overflow-hidden flex items-center shadow-inner mt-4`}>
      <motion.div
        className="flex gap-6 px-4"
        animate={{ x: [0, -80] }}
        transition={{ duration: 3, repeat: Infinity, ease: 'linear' }}
      >
        {[...Array(6)].map((_, i) => (
          <div key={i} className={`w-10 h-8 ${isLight ? 'bg-fuchsia-100' : 'bg-[#3d1a00]'} border border-fuchsia-500/30 rounded-md shadow-lg flex items-center justify-center text-[6px] opacity-80 font-black`}>PACK</div>
        ))}
      </motion.div>
    </div>
  </div>
);

export default Dashboard;
