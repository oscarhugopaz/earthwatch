/* Earthwatch — charts, copy buttons, and the static viewer prototype. */

const DATA_URL = "data/vineyard.json";

const FALLBACK = {
  watch: {
    name: "vineyard",
    title: "Valle de Colchagua",
    status: "active",
    area: "Valle de Colchagua, Chile",
    bbox: [-70.8, -33.6, -70.4, -33.3],
    window: "90d",
    every: "24h",
    ttl: "14d",
    visibility: "unlisted",
    expires_at: "2026-12-24T18:00:00Z"
  },
  metrics: [
    {
      observation: "vegetation",
      index: "NDVI",
      interval: "P10D",
      scenes: 46,
      mean_cloud_cover: 58.9,
      best_scene: "2026-11-13T14:36:49.024Z",
      series: [
        { from: "2026-09-11", to: "2026-09-21", mean: 0.321 },
        { from: "2026-09-21", to: "2026-10-01", mean: null },
        { from: "2026-10-01", to: "2026-10-11", mean: 0.338 },
        { from: "2026-10-11", to: "2026-10-21", mean: 0.364 },
        { from: "2026-10-21", to: "2026-10-31", mean: 0.141 },
        { from: "2026-10-31", to: "2026-11-10", mean: 0.378 },
        { from: "2026-11-10", to: "2026-11-20", mean: 0.292 },
        { from: "2026-11-20", to: "2026-11-30", mean: 0.310 },
        { from: "2026-11-30", to: "2026-12-10", mean: 0.013 }
      ]
    }
  ]
};

function formatDate(value) {
  if (!value) return "—";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return new Intl.DateTimeFormat("en-GB", { day: "2-digit", month: "short" }).format(date);
}

function formatValue(value, digits = 2) {
  if (value === null || value === undefined || Number.isNaN(value)) return "—";
  return Number(value).toFixed(digits);
}

function domainFor(series) {
  const values = series.map((point) => point.mean).filter((value) => value !== null && value !== undefined);
  if (!values.length) return [0, 1];
  let min = Math.min(...values);
  let max = Math.max(...values);
  if (min === max) {
    min -= 0.1;
    max += 0.1;
  }
  const pad = (max - min) * 0.18;
  min -= pad;
  max += pad;
  return [min, max];
}

function buildSegments(series) {
  const segments = [];
  let current = [];
  for (const point of series) {
    if (point.mean === null || point.mean === undefined) {
      if (current.length) segments.push(current);
      current = [];
    } else {
      current.push(point);
    }
  }
  if (current.length) segments.push(current);
  return segments;
}

function renderSeries(svg, series, options = {}) {
  if (!svg || !series) return;
  const width = options.width || 560;
  const height = options.height || 120;
  const padX = options.padX ?? 6;
  const padY = options.padY ?? 12;
  const [min, max] = options.domain || domainFor(series);
  const innerW = width - padX * 2;
  const innerH = height - padY * 2;
  const step = series.length > 1 ? innerW / (series.length - 1) : 0;

  const x = (index) => padX + step * index;
  const y = (value) => padY + innerH - ((value - min) / (max - min)) * innerH;

  const ns = "http://www.w3.org/2000/svg";
  svg.innerHTML = "";

  const defs = document.createElementNS(ns, "defs");
  defs.innerHTML = `
    <linearGradient id="chartFill" x1="0" y1="0" x2="0" y2="1">
      <stop offset="0%" stop-color="#c8f56a" stop-opacity="0.18"/>
      <stop offset="100%" stop-color="#c8f56a" stop-opacity="0"/>
    </linearGradient>
  `;
  svg.appendChild(defs);

  for (let i = 0; i <= 3; i += 1) {
    const gy = padY + (innerH / 3) * i;
    const line = document.createElementNS(ns, "line");
    line.setAttribute("x1", padX);
    line.setAttribute("x2", width - padX);
    line.setAttribute("y1", gy);
    line.setAttribute("y2", gy);
    line.setAttribute("stroke", "rgba(232,241,234,0.075)");
    line.setAttribute("stroke-width", "1");
    line.setAttribute("stroke-dasharray", i === 3 ? "0" : "3 5");
    svg.appendChild(line);
  }

  const segments = buildSegments(series);
  const visibleIndices = new Set();
  for (const segment of segments) {
    if (segment.length < 2) continue;
    for (const point of segment) visibleIndices.add(series.indexOf(point));
  }

  for (const segment of segments) {
    if (segment.length === 1) continue;
    const points = segment.map((point) => {
      const index = series.indexOf(point);
      return [x(index), y(point.mean)];
    });
    const path = points.map(([px, py], index) => `${index === 0 ? "M" : "L"} ${px.toFixed(1)} ${py.toFixed(1)}`).join(" ");
    const line = document.createElementNS(ns, "path");
    line.setAttribute("d", path);
    line.setAttribute("fill", "none");
    line.setAttribute("stroke", "#c8f56a");
    line.setAttribute("stroke-width", options.strokeWidth || "2.4");
    line.setAttribute("stroke-linecap", "round");
    line.setAttribute("stroke-linejoin", "round");
    svg.appendChild(line);

    const first = points[0];
    const last = points[points.length - 1];
    const area = document.createElementNS(ns, "path");
    area.setAttribute("d", `${path} L ${last[0].toFixed(1)} ${(height - padY).toFixed(1)} L ${first[0].toFixed(1)} ${(height - padY).toFixed(1)} Z`);
    area.setAttribute("fill", "url(#chartFill)");
    svg.appendChild(area);
  }

  series.forEach((point, index) => {
    if (point.mean === null || point.mean === undefined) return;
    if (!visibleIndices.has(index)) return;
    const circle = document.createElementNS(ns, "circle");
    circle.setAttribute("cx", x(index).toFixed(1));
    circle.setAttribute("cy", y(point.mean).toFixed(1));
    circle.setAttribute("r", options.dotRadius || "3");
    circle.setAttribute("fill", "#07100c");
    circle.setAttribute("stroke", "#c8f56a");
    circle.setAttribute("stroke-width", "2");
    const title = document.createElementNS(ns, "title");
    title.textContent = `${point.from}: ${Number(point.mean).toFixed(3)}`;
    circle.appendChild(title);
    svg.appendChild(circle);
  });

  if (options.lastLabel && series.length) {
    const last = series[series.length - 1];
    if (last.mean !== null && last.mean !== undefined) {
      const label = document.createElementNS(ns, "text");
      label.setAttribute("x", (x(series.length - 1) - 4).toFixed(1));
      label.setAttribute("y", (y(last.mean) - 10).toFixed(1));
      label.setAttribute("text-anchor", "end");
      label.setAttribute("fill", "#c8f56a");
      label.setAttribute("font-family", "JetBrains Mono, monospace");
      label.setAttribute("font-size", "10");
      label.textContent = Number(last.mean).toFixed(2);
      svg.appendChild(label);
    }
  }
}

function latestValue(metric) {
  const points = (metric.series || []).filter((point) => point.mean !== null && point.mean !== undefined);
  return points.length ? points[points.length - 1].mean : null;
}

function meanValue(metric) {
  const points = (metric.series || []).filter((point) => point.mean !== null && point.mean !== undefined);
  if (!points.length) return null;
  return points.reduce((sum, point) => sum + point.mean, 0) / points.length;
}

function renderLanding(data) {
  const svg = document.getElementById("ndvi-chart");
  if (!svg) return;
  const vegetation = data.metrics.find((metric) => metric.observation === "vegetation") || data.metrics[0];
  renderSeries(svg, vegetation.series, { domain: [0, 0.45], lastLabel: true });
}

function renderViewer(data) {
  const root = document.querySelector("[data-viewer]");
  if (!root) return;
  const { watch, metrics } = data;

  const title = document.querySelector("[data-watch-title]");
  if (title) title.textContent = watch.title;
  const area = document.querySelector("[data-watch-area]");
  if (area) area.textContent = watch.area;
  const status = document.querySelector("[data-watch-status]");
  if (status) status.textContent = watch.status;
  const expires = document.querySelector("[data-watch-expires]");
  if (expires) expires.textContent = formatDate(watch.expires_at);
  const bbox = document.querySelector("[data-watch-bbox]");
  if (bbox) bbox.textContent = watch.bbox.map((value) => Number(value).toFixed(1)).join(", ");
  const cadence = document.querySelector("[data-watch-cadence]");
  if (cadence) cadence.textContent = `${watch.window} window · every ${watch.every}`;
  const visibility = document.querySelector("[data-watch-visibility]");
  if (visibility) visibility.textContent = watch.visibility;

  const metricRoot = document.querySelector("[data-metrics]");
  if (metricRoot) {
    metricRoot.innerHTML = "";
    metrics.forEach((metric, index) => {
      const card = document.createElement("article");
      card.className = "metric-card";
      const latest = latestValue(metric);
      const mean = meanValue(metric);
      card.innerHTML = `
        <header class="metric-head">
          <div>
            <p class="metric-kicker">${metric.observation} · ${metric.index}</p>
            <h2>${metric.index} <span>${metric.interval}</span></h2>
          </div>
          <div class="metric-value">
            <strong>${formatValue(latest, 2)}</strong>
            <span>latest</span>
          </div>
        </header>
        <div class="metric-chart">
          <svg class="chart chart-large" data-chart="${index}" viewBox="0 0 760 220" preserveAspectRatio="none" role="img" aria-label="${metric.index} series"></svg>
        </div>
        <div class="metric-foot">
          <span>90d mean <strong>${formatValue(mean, 2)}</strong></span>
          <span>${metric.scenes} scenes</span>
          <span>${formatValue(metric.mean_cloud_cover, 1)}% cloud</span>
          <span>best ${formatDate(metric.best_scene)}</span>
        </div>
        <div class="metric-table">
          <div class="table-row table-head"><span>From</span><span>To</span><span>${metric.index}</span></div>
          ${metric.series.map((point) => `
            <div class="table-row">
              <span>${point.from}</span>
              <span>${point.to}</span>
              <span class="${point.mean === null ? "empty" : ""}">${point.mean === null ? "no data" : formatValue(point.mean, 3)}</span>
            </div>
          `).join("")}
        </div>
      `;
      metricRoot.appendChild(card);
      const chart = card.querySelector("[data-chart]");
      renderSeries(chart, metric.series, {
        width: 760,
        height: 220,
        padX: 8,
        padY: 18,
        strokeWidth: "2.8",
        dotRadius: "3.6",
        lastLabel: true
      });
    });
  }

  const source = document.querySelector("[data-source]");
  if (source && data.source) source.textContent = data.source;
}

async function loadData() {
  try {
    const response = await fetch(DATA_URL, { cache: "no-store" });
    if (!response.ok) throw new Error(`HTTP ${response.status}`);
    return await response.json();
  } catch (error) {
    console.warn("Using fallback demo data:", error);
    return FALLBACK;
  }
}

function setupViewerTabs() {
  const tabs = Array.from(document.querySelectorAll("[data-viewer-tab]"));
  const panels = Array.from(document.querySelectorAll("[data-viewer-panel]"));
  if (!tabs.length || !panels.length) return;

  tabs.forEach((tab) => {
    tab.addEventListener("click", () => {
      const key = tab.getAttribute("data-viewer-tab");
      tabs.forEach((item) => {
        const active = item === tab;
        item.classList.toggle("active", active);
        item.setAttribute("aria-selected", active ? "true" : "false");
      });
      panels.forEach((panel) => {
        panel.classList.toggle("active", panel.getAttribute("data-viewer-panel") === key);
      });
    });
  });
}

function setupCopyButtons() {
  const texts = {
    "yaml-spec": document.getElementById("yaml-spec")?.innerText || "",
    "cli-commands": "earth watch init --supabase <project>\nearth watch apply -f earthwatch.yaml\nearth watch viewer deploy --target vercel\nearth watch get vineyard --watch",
    "file-commands": "earth watch up -f earthwatch.yaml --viewer vercel"
  };

  document.querySelectorAll("[data-copy]").forEach((button) => {
    button.addEventListener("click", async () => {
      const key = button.getAttribute("data-copy");
      const text = texts[key] || "";
      if (!text) return;
      try {
        await navigator.clipboard.writeText(text);
      } catch (error) {
        const textarea = document.createElement("textarea");
        textarea.value = text;
        textarea.setAttribute("readonly", "");
        textarea.style.position = "fixed";
        textarea.style.opacity = "0";
        document.body.appendChild(textarea);
        textarea.select();
        document.execCommand("copy");
        textarea.remove();
      }
      const original = button.textContent;
      button.textContent = "Copied";
      button.classList.add("copied");
      window.setTimeout(() => {
        button.textContent = original;
        button.classList.remove("copied");
      }, 1400);
    });
  });
}

async function init() {
  setupCopyButtons();
  setupViewerTabs();
  const data = await loadData();
  renderLanding(data);
  renderViewer(data);
}

if (document.readyState === "loading") {
  document.addEventListener("DOMContentLoaded", init);
} else {
  init();
}
