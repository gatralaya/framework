import{a as v}from"./chunks/docs-chunk-TGDC3QX2.js";import{a as N}from"./chunks/docs-chunk-BLGRFOMU.js";import{e as y,f as w}from"./chunks/docs-chunk-PN4MDQLD.js";import{B as g,C as h,D as k,H as b,K as x,a as U,b as B,c as f,d as t,e as l}from"./chunks/docs-chunk-IZODJXKR.js";import{d as n}from"./chunks/docs-chunk-HCFLTLHF.js";var M=n(B(),1);var D=n(U(),1);var I=`# Panduan Dasbor

Dasbor menampilkan modul yang tersedia pada instalasi Gatra Framework.

## Membuka modul

- Buka modul dari navigasi kiri atau kartu fitur.
- Kartu **Backlog** membuka task aktif berstatus **Belum dikerjakan** yang
  belum masuk sprint.
- Ciutkan navigasi untuk memperluas area kerja.

## Akun dan preferensi

- Gunakan menu akun, kontrol tema, dan kontrol bahasa di bagian kanan atas
  untuk mengatur sesi dan tampilan.
`;var A=`# Dashboard Guide

The dashboard lists the modules available in this Gatra Framework installation.

## Open a module

- Open a module from the left navigation or a feature card.
- The **Backlog** card opens active **To do** tasks that are not in a sprint.
- Collapse the navigation to make more room for your work.

## Account and preferences

- Use the account menu, theme control, and language control in the top-right
  area to manage your session and display preferences.
`;var p=n(l(),1);function _(){return(0,p.jsx)("section",{"aria-label":t("index.manual.title"),className:"p-4",children:(0,p.jsx)(N,{content:f()==="en"?A:I,emptyLabel:t("index.manual.empty"),compact:!0})})}var e=n(l(),1);function j({featureCount:s}){return(0,e.jsxs)("div",{role:"status","aria-label":t("auth.form.loading"),"aria-busy":"true",className:"flex min-h-full w-full flex-col gap-6",children:[(0,e.jsx)("div",{className:"min-h-56 w-full animate-pulse rounded-none bg-slate-200 dark:bg-slate-800"}),s>0&&(0,e.jsx)("div",{className:"grid flex-1 auto-rows-fr grid-cols-2 gap-4 md:grid-cols-2 xl:grid-cols-3",children:Array.from({length:s},(r,i)=>(0,e.jsx)("div",{className:"min-h-40 w-full animate-pulse rounded-none bg-slate-200 dark:bg-slate-800"},i))})]})}function G({feature:s}){let r=g(s);return(0,e.jsx)(r,{"aria-hidden":"true",className:"h-5 w-5"})}function T({initial:s}){let[r,,i]=y(s?.user??null);(0,D.useEffect)(()=>{r&&window.location.pathname==="/app"&&window.history.replaceState(null,"",`/${r.email}/app${window.location.search}${window.location.hash}`)},[r]);let E=s?.env??"development",u=s?.path??"/app",c=h(s?.menu,r?.email),o=(c??[]).filter(a=>a.key!=="dashboard"&&a.href!==u).flatMap(a=>{if(a.visibilityEndpoint)return[];if(a.key!=="tasks")return[a];let K=a.href.split("?")[0]+"?view=backlog";return[a,{key:"tasks-backlog",href:K,labelKey:"tasks.view.backlog",descKey:"app.dashboard.backlog_desc"}]}),d=o.findIndex(a=>a.key==="tasks-backlog"),m=o.findIndex(a=>a.key==="workspaces");if(d>=0&&m>=0&&d>m){let[a]=o.splice(d,1);a&&o.splice(m,0,a)}return(0,e.jsx)(x,{title:(0,e.jsx)(b,{children:t("app.menu.dashboard")}),nav:(0,e.jsx)(k,{items:c,path:u,username:r?.email}),rightPanel:(0,e.jsx)(_,{}),mainClassName:"px-3 py-4 sm:px-6 sm:py-6 md:px-8 md:py-8 xl:px-10",rightHeader:(0,e.jsxs)("span",{className:"hidden h-8 min-w-0 items-center gap-2 rounded-full border border-slate-200 bg-white/70 px-3 text-xs font-medium text-slate-600 backdrop-blur md:inline-flex dark:border-slate-700 dark:bg-slate-900/70 dark:text-slate-300",children:[(0,e.jsx)("span",{className:"h-1.5 w-1.5 shrink-0 rounded-full bg-emerald-500"}),(0,e.jsx)("span",{className:"truncate",children:E})]}),mobileActions:(0,e.jsx)(w,{user:r,loading:i}),children:i?(0,e.jsx)(j,{featureCount:o.length}):(0,e.jsxs)("div",{className:"flex min-h-full w-full flex-col gap-6",children:[(0,e.jsxs)(v,{className:"relative flex min-h-48 flex-col justify-end overflow-hidden p-5 sm:min-h-56 sm:p-8 md:min-h-64 md:p-10",children:[(0,e.jsx)("div",{"aria-hidden":"true",className:"pointer-events-none absolute -right-20 -top-24 h-72 w-72 rounded-full bg-gradient-to-br from-sky-400/20 to-indigo-500/10 blur-3xl"}),(0,e.jsxs)("div",{className:"relative",children:[(0,e.jsx)("p",{className:"text-xs font-semibold uppercase tracking-[0.18em] text-slate-400 dark:text-slate-500",children:t("app.menu.dashboard")}),(0,e.jsx)("h2",{className:"mt-2 text-xl font-semibold tracking-tight sm:mt-3 sm:text-3xl md:text-4xl",children:r?t("app.dashboard.user",{email:r.email}):t("app.dashboard.guest")}),(0,e.jsx)("p",{className:"mt-2 max-w-2xl text-sm leading-relaxed text-slate-500 sm:mt-3 sm:text-base dark:text-slate-400",children:t("app.dashboard.subtitle")})]})]}),o.length>0&&(0,e.jsx)("div",{className:"grid flex-1 auto-rows-fr grid-cols-2 gap-2 sm:gap-4 md:grid-cols-2 xl:grid-cols-3",children:o.map(a=>(0,e.jsxs)("a",{href:a.href,className:"card group flex min-h-36 flex-col justify-between rounded-none p-3 text-sm transition hover:border-sky-300 hover:shadow-md sm:min-h-40 sm:p-6 sm:text-base dark:hover:border-sky-800 md:p-8",children:[(0,e.jsxs)("div",{className:"flex min-w-0 items-start justify-between gap-2 sm:gap-4",children:[(0,e.jsx)("span",{className:"font-semibold tracking-tight",children:t(a.labelKey)}),(0,e.jsx)("span",{className:"inline-flex h-8 w-8 shrink-0 items-center justify-center border border-slate-200 bg-slate-50 text-slate-500 transition-colors sm:h-9 sm:w-9 group-hover:border-sky-200 group-hover:bg-sky-50 group-hover:text-sky-600 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-400 dark:group-hover:border-sky-800 dark:group-hover:bg-sky-950 dark:group-hover:text-sky-400",children:(0,e.jsx)(G,{feature:a.key})})]}),a.descKey&&(0,e.jsx)("span",{className:"mt-4 flex items-end justify-between gap-4 text-sm leading-relaxed text-slate-500 dark:text-slate-400",children:(0,e.jsx)("span",{children:t(a.descKey)})})]},a.key))})]})})}var F=n(l(),1),C=document.getElementById("app");if(!C)throw new Error("elemen #app tidak tersedia untuk hidrasi");var L=window.__INITIAL_DATA__??{};(0,M.createRoot)(C).render((0,F.jsx)(T,{initial:L}));
