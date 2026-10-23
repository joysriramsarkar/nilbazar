/**
 * Alap Web Client Runtime (alap-runtime.js)
 * Declarative component engine & state manager for Nilang applications on the Web
 * Architecture: Alap Framework v1.0.0
 */

(function (global) {
  'use strict';

  class AlapEventEmitter {
    constructor() {
      this.events = {};
    }
    on(event, listener) {
      if (!this.events[event]) this.events[event] = [];
      this.events[event].push(listener);
    }
    emit(event, data) {
      if (this.events[event]) {
        this.events[event].forEach(fn => fn(data));
      }
    }
  }

  class AlapAudioSynthesizer {
    constructor() {
      this.ctx = null;
    }
    init() {
      if (!this.ctx && (window.AudioContext || window.webkitAudioContext)) {
        const AudioCtx = window.AudioContext || window.webkitAudioContext;
        this.ctx = new AudioCtx();
      }
    }
    playClick() {
      try {
        this.init();
        if (!this.ctx) return;
        const osc = this.ctx.createOscillator();
        const gain = this.ctx.createGain();
        osc.type = 'sine';
        osc.frequency.setValueAtTime(800, this.ctx.currentTime);
        osc.frequency.exponentialRampToValueAtTime(400, this.ctx.currentTime + 0.05);
        gain.gain.setValueAtTime(0.08, this.ctx.currentTime);
        gain.gain.exponentialRampToValueAtTime(0.001, this.ctx.currentTime + 0.05);
        osc.connect(gain);
        gain.connect(this.ctx.destination);
        osc.start();
        osc.stop(this.ctx.currentTime + 0.05);
      } catch (e) {
        // Audio policy ignore
      }
    }
    playSuccessChime() {
      try {
        this.init();
        if (!this.ctx) return;
        const now = this.ctx.currentTime;
        [523.25, 659.25, 783.99, 1046.50].forEach((freq, i) => {
          const osc = this.ctx.createOscillator();
          const gain = this.ctx.createGain();
          osc.type = 'triangle';
          osc.frequency.setValueAtTime(freq, now + i * 0.08);
          gain.gain.setValueAtTime(0.1, now + i * 0.08);
          gain.gain.exponentialRampToValueAtTime(0.001, now + i * 0.08 + 0.25);
          osc.connect(gain);
          gain.connect(this.ctx.destination);
          osc.start(now + i * 0.08);
          osc.stop(now + i * 0.08 + 0.25);
        });
      } catch (e) {
        // Audio policy ignore
      }
    }
  }

  class AlapRuntime {
    constructor() {
      this.version = "1.0.0";
      this.language = "Nilang";
      this.compiler = "Nilang Compiler v0.1.0";
      this.bus = new AlapEventEmitter();
      this.audio = new AlapAudioSynthesizer();
      this.grantedCapabilities = new Set(["stdout", "stdin", "clock", "random", "network", "filesystem"]);
    }

    hasCapability(cap) {
      return this.grantedCapabilities.has(cap.toLowerCase());
    }

    assertCapability(cap) {
      if (!this.hasCapability(cap)) {
        throw new Error(`E0201: capability denied: requires [${cap}]`);
      }
    }

    formatCurrency(amount, currency = "BDT") {
      if (currency === "BDT") {
        return "৳" + Number(amount).toLocaleString('bn-BD');
      }
      return "$" + Number(amount).toFixed(2);
    }
  }

  global.Alap = new AlapRuntime();
})(window);
