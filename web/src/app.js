const pages = [
  "Overview",
  "Recipe library",
  "Retention planner",
  "Storage topology",
  "Verification",
  "Restore drills",
  "Documentation",
];
let recipes = [],
  selected = "balanced-retention",
  page = 0;
const main = document.querySelector("#main");
const el = (s) => document.querySelector(s);
const api = async (path, opts) => {
  let r = await fetch("/api/v1/" + path, opts);
  if (!r.ok) throw Error(await r.text());
  return r.json();
};
const recipe = () => recipes.find((r) => r.id === selected);
const esc = (s) =>
  String(s).replace(
    /[&<>"']/g,
    (c) =>
      ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[
        c
      ],
  );
function timeline(r) {
  return (
    '<div class="timeline" role="img" aria-label="Hot ' +
    r.hot_days +
    " days, warm " +
    r.warm_days +
    " days, cold " +
    r.cold_days +
    ' days">' +
    ["hot", "warm", "cold"]
      .map(
        (k) =>
          '<div class="segment ' +
          k +
          '" style="flex:' +
          r[k + "_days"] +
          '"><span>' +
          k +
          "</span><span>" +
          r[k + "_days"] +
          "d</span></div>",
      )
      .join("") +
    '</div><div class="legend">' +
    ["hot", "warm", "cold"]
      .map(
        (k) =>
          '<span><i class="dot ' +
          k +
          '"></i>' +
          k +
          " " +
          r[k + "_days"] +
          " days</span>",
      )
      .join("") +
    "<span>Expire at day " +
    r.delete_days +
    "</span></div>"
  );
}
function selector() {
  return (
    '<label>Selected recipe<select id="select">' +
    recipes
      .map(
        (r) =>
          '<option value="' +
          r.id +
          '" ' +
          (r.id === selected ? "selected" : "") +
          ">" +
          esc(r.description) +
          "</option>",
      )
      .join("") +
    "</select></label>"
  );
}
function nav() {
  el("#nav").innerHTML = pages
    .map(
      (p, i) =>
        "<button " +
        (i === page ? 'aria-current="page"' : "") +
        ' data-page="' +
        i +
        '">' +
        p +
        "</button>",
    )
    .join("");
  document.querySelectorAll("[data-page]").forEach(
    (b) =>
      (b.onclick = () => {
        page = +b.dataset.page;
        render();
      }),
  );
}
async function render() {
  nav();
  let r = recipe();
  if (!r) return;
  let head =
    '<div class="eyebrow">OPERATIONS / ' +
    pages[page].toUpperCase() +
    "</div><h1>" +
    pages[page] +
    "</h1>";
  if (page === 0) {
    main.innerHTML =
      head +
      '<p>Explore retention policies and their storage lifecycle.</p><div class="grid"><div class="metric"><small>SUPPORTED RELEASE</small><strong>26.8.70.13</strong></div><div class="metric"><small>STORAGE TIERS</small><strong>3</strong></div><div class="metric"><small>VERIFICATION</small><strong id="verification-status">Demo</strong></div></div><p>Estimated retained storage at 1 million events/day and 500 compressed bytes/event: ' +
      (r.delete_days * 0.5).toFixed(1) +
      ' GB.</p><section class="panel"><h2>Retention lifecycle</h2>' +
      selector() +
      timeline(r) +
      "<p>Ingestion → local hot → local warm → cold → expiration</p></section>";
  }
  if (page === 0) {
    try {
      const evidence = await api("verification");
      const status = el("#verification-status");
      if (status && page === 0)
        status.textContent = evidence.demo
          ? "Demo"
          : evidence.status || "Recorded";
    } catch {
      const status = el("#verification-status");
      if (status && page === 0) status.textContent = "Unavailable";
    }
  }
  if (page === 1) {
    main.innerHTML =
      head +
      recipes
        .map(
          (x) =>
            '<section class="panel"><h2>' +
            esc(x.description) +
            "</h2>" +
            timeline(x) +
            "<p>Version " +
            esc(x.version) +
            " · ClickHouse " +
            esc(x.supported_versions.join(", ")) +
            "</p><p>" +
            esc(x.limitations) +
            '</p><details><summary>SQL and configuration</summary><pre id="sql-' +
            x.id +
            '">Loading…</pre><button data-download="' +
            x.id +
            '">Download SQL</button><details><summary>Local storage XML</summary><pre id="local-' +
            x.id +
            '"></pre></details><button data-xml="local" data-id="' +
            x.id +
            '">Download local XML</button><details><summary>R2 storage XML</summary><pre id="r2-' +
            x.id +
            '"></pre><button data-xml="r2" data-id="' +
            x.id +
            '">Download R2 XML</button></details></details></section>',
        )
        .join("");
    for (let x of recipes) {
      let d = await api("recipes/" + x.id);
      let p = el("#sql-" + x.id);
      if (p) p.textContent = d.sql + ";";
      if (el("#local-" + x.id)) el("#local-" + x.id).textContent = d.local_xml;
      if (el("#r2-" + x.id)) el("#r2-" + x.id).textContent = d.r2_xml;
    }
    document.querySelectorAll("[data-xml]").forEach(
      (b) =>
        (b.onclick = async () => {
          let d = await api("recipes/" + b.dataset.id);
          download(b.dataset.xml + "-storage.xml", d[b.dataset.xml + "_xml"]);
        }),
    );
    document.querySelectorAll("[data-download]").forEach(
      (b) =>
        (b.onclick = async () => {
          let d = await api("recipes/" + b.dataset.download);
          download(b.dataset.download + ".sql", d.sql + ";");
        }),
    );
  }
  if (page === 2) {
    main.innerHTML =
      head +
      '<p>Modeled estimates using decimal GB and steady daily volume.</p><section class="panel"><form id="planner"><div class="controls">' +
      [
        ["events", "Events per day", 1000000],
        ["bytes", "Compressed bytes per event", 500],
        ["hot", "Hot days", r.hot_days],
        ["warm", "Warm days", r.warm_days],
        ["cold", "Cold days", r.cold_days],
        ["hot_cost", "Hot $/GB month", 0.023],
        ["warm_cost", "Warm $/GB month", 0.012],
        ["cold_cost", "Cold $/GB month", 0.01],
      ]
        .map(
          ([k, l, v]) =>
            "<label>" +
            l +
            '<input required type="number" min="0" step="any" name="' +
            k +
            '" value="' +
            v +
            '"></label>',
        )
        .join("") +
      '</div></form></section><section class="panel" id="result"></section>';
    let form = el("#planner");
    async function update() {
      if (!form.reportValidity()) return;
      let i = Object.fromEntries(
        [...new FormData(form)].map(([k, v]) => [k, +v]),
      );
      try {
        let p = await api("plan", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(i),
        });
        el("#result").innerHTML =
          "<h2>Modeled capacity</h2><strong>" +
          p.total_gb.toFixed(2) +
          ' GB</strong><div class="timeline">' +
          p.gb
            .map(
              (v, n) =>
                '<div class="segment ' +
                ["hot", "warm", "cold"][n] +
                '" style="flex:' +
                (v || 0.0001) +
                '">' +
                v.toFixed(1) +
                "</div>",
            )
            .join("") +
          "</div><p>Monthly $" +
          p.monthly.toFixed(2) +
          " · Hot only $" +
          p.hot_only.toFixed(2) +
          " · Savings $" +
          p.savings.toFixed(2) +
          "</p><p>Tier costs: " +
          p.costs
            .map((c, n) => ["Hot", "Warm", "Cold"][n] + " $" + c.toFixed(2))
            .join(" · ") +
          "</p><p>Daily migrations " +
          p.migration_gb.toFixed(2) +
          ' GB across two boundaries.</p><button id="export">Export plan</button>';
        el("#export").onclick = () =>
          download(
            "plan.json",
            JSON.stringify({ input: i, estimate: p }, null, 2),
          );
      } catch (e) {
        el("#result").textContent = e.message;
      }
    }
    form.oninput = update;
    form.onsubmit = (e) => e.preventDefault();
    update();
  }
  if (page === 3)
    main.innerHTML =
      head +
      '<span class="badge">Reference configuration</span><section class="panel"><h2>ClickHouse · tiered policy</h2><div class="topology"><div class="node"><i class="dot hot"></i>Hot<br>Local disk</div><div class="node"><i class="dot warm"></i>Warm<br>Separate local volume</div><div class="node"><i class="dot cold"></i>Cold<br>Local test or R2</div></div><p>Backup destination: independent configured backups disk. Reference topology is not a live inspection.</p></section>';
  if (page === 3) {
    try {
      let t = await api("topology");
      if (t.mode === "live" && page === 3) {
        main.innerHTML =
          head +
          '<span class="badge">Live server inspection</span><section class="panel"><h2>Disks</h2><pre id="disks"></pre><h2>Storage policies</h2><pre id="policies"></pre></section>';
        el("#disks").textContent = JSON.stringify(t.disks.data, null, 2);
        el("#policies").textContent = JSON.stringify(t.policies.data, null, 2);
      }
    } catch (e) {
      if (page === 3)
        main.innerHTML =
          head +
          "<p>Live topology unavailable. Check the server connection.</p>";
    }
  }
  if (page === 4 || page === 5) {
    let d = await api(page === 4 ? "verification" : "drills");
    main.innerHTML =
      head +
      '<span class="badge">' +
      (d.demo ? "Demo data · not executed" : "Recorded CLI evidence") +
      '</span><section class="panel"><h2>' +
      esc(d.recipe) +
      "</h2><p>Status " +
      esc(d.demo ? "demo" : d.status || "recorded") +
      "</p><p>Duration " +
      esc(d.duration) +
      " · Recovery " +
      esc(d.recovery_duration || "—") +
      "</p>" +
      d.assertions
        .map(
          (a) =>
            "<p>" +
            esc(a.name) +
            " · " +
            (a.passed ? "Passed" : "Failed or simulated") +
            " · expected " +
            esc(a.expected) +
            " · " +
            esc(a.observed) +
            "</p>",
        )
        .join("") +
      '<p>Run the CLI with confirmation to produce real evidence.</p><button id="export">Export report</button></section>';
    el("#export").onclick = () =>
      download(
        d.demo ? "demo-report.json" : "report.json",
        JSON.stringify(d, null, 2),
      );
  }
  if (page === 6)
    main.innerHTML =
      head +
      '<section class="panel"><h2>Operator quick start</h2><pre>make up\nmake test-integration\nmake test-restore\ngo run ./cmd/retentionctl verify --recipe balanced-retention --confirm</pre><p>Review the repository README and docs for TTL semantics, safety and R2 setup.</p></section>';
  if (el("#select"))
    el("#select").onchange = (e) => {
      selected = e.target.value;
      render();
    };
}
function download(name, text) {
  let u = URL.createObjectURL(new Blob([text], { type: "text/plain" }));
  let a = document.createElement("a");
  a.href = u;
  a.download = name;
  a.click();
  setTimeout(() => URL.revokeObjectURL(u), 1000);
}
el("#theme").onclick = () => {
  document.body.classList.toggle("light");
  localStorage.setItem(
    "theme",
    document.body.classList.contains("light") ? "light" : "dark",
  );
};
if (localStorage.getItem("theme") === "light")
  document.body.classList.add("light");
api("recipes")
  .then((r) => {
    recipes = r;
    render();
  })
  .catch((e) => (main.textContent = e.message));
