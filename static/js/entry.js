import{a as w}from"./chunks/docs-chunk-TU5Q6S5T.js";import{a as N}from"./chunks/docs-chunk-CRRF4GCP.js";import{e as y,f as v}from"./chunks/docs-chunk-DZSF5GD5.js";import{B as k,C as g,D as f,H as b,K as x,a as C,b as P,c,d as t,e as i}from"./chunks/docs-chunk-QRKNFSFJ.js";import{d as s}from"./chunks/docs-chunk-HCFLTLHF.js";var F=s(P(),1);var D=s(C(),1);var I=`# Panduan Dasbor

Dasbor adalah titik awal untuk ruang kerja Gatra Framework. Gunakan halaman ini untuk
menemukan modul yang tersedia dan membuka area yang ingin Anda gunakan.

## Membuka modul

- Pilih modul dari navigasi di sebelah kiri atau kartu fitur di panel utama.
- Pilih kartu untuk masuk ke modul yang dijelaskan pada kartu tersebut.
- Kartu **Backlog** membuka tampilan khusus task Todo yang belum masuk sprint.
- Ciutkan navigasi saat Anda membutuhkan ruang lebih luas di panel utama.

## Akun dan preferensi

- Gunakan menu akun di bagian kanan atas untuk mengelola sesi.
- Gunakan kontrol tema untuk beralih antara tampilan gelap dan terang.
- Gunakan kontrol bahasa untuk memilih Bahasa Indonesia atau English.

Dasbor menyesuaikan diri dengan modul yang diaktifkan pada instalasi Gatra Framework ini.
`;var A=`# Dashboard Guide

The dashboard is the starting point for the Gatra Framework workspace. Use it to find
available modules and open the area you want to work in.

## Open a module

- Select a module from the navigation on the left or a feature card in the main panel.
- Select a card to enter the module described on that card.
- The **Backlog** card opens the dedicated view for Todo tasks that are not assigned to a sprint.
- Collapse the navigation when you need more room in the main panel.

## Account and preferences

- Use the account menu in the top-right area to manage your session.
- Use the theme control to switch between dark and light appearance.
- Use the language control to choose Indonesian or English.

The dashboard adapts to the modules enabled for this Gatra Framework installation.
`;var u=s(i(),1);function _(){return(0,u.jsx)("section",{"aria-label":t("index.manual.title"),className:"p-4",children:(0,u.jsx)(N,{content:c()==="en"?A:I,emptyLabel:t("index.manual.empty"),compact:!0})})}var a=s(i(),1);function j({featureCount:r}){return(0,a.jsxs)("div",{role:"status","aria-label":t("auth.form.loading"),"aria-busy":"true",className:"flex min-h-full w-full flex-col gap-6",children:[(0,a.jsx)("div",{className:"min-h-56 w-full animate-pulse rounded-none bg-slate-200 dark:bg-slate-800"}),r>0&&(0,a.jsx)("div",{className:"grid flex-1 auto-rows-fr grid-cols-2 gap-4 md:grid-cols-2 xl:grid-cols-3",children:Array.from({length:r},(n,l)=>(0,a.jsx)("div",{className:"min-h-40 w-full animate-pulse rounded-none bg-slate-200 dark:bg-slate-800"},l))})]})}function B({feature:r}){let n=k(r);return(0,a.jsx)(n,{"aria-hidden":"true",className:"h-5 w-5"})}function T({initial:r}){let[n,,l]=y(r?.user??null);(0,D.useEffect)(()=>{n&&window.location.pathname==="/app"&&window.history.replaceState(null,"",`/${n.email}/app${window.location.search}${window.location.hash}`)},[n]);let E=r?.env??"development",p=r?.path??"/app",h=g(r?.menu,n?.email),o=(h??[]).filter(e=>e.key!=="dashboard"&&e.href!==p).flatMap(e=>{if(e.visibilityEndpoint)return[];if(e.key!=="tasks")return[e];let M=e.href.split("?")[0]+"?view=backlog";return[e,{key:"tasks-backlog",href:M,labelKey:"tasks.view.backlog",descKey:"app.dashboard.backlog_desc"}]}),d=o.findIndex(e=>e.key==="tasks-backlog"),m=o.findIndex(e=>e.key==="workspaces");if(d>=0&&m>=0&&d>m){let[e]=o.splice(d,1);e&&o.splice(m,0,e)}return(0,a.jsx)(x,{title:(0,a.jsx)(b,{children:t("app.menu.dashboard")}),nav:(0,a.jsx)(f,{items:h,path:p,username:n?.email}),rightPanel:(0,a.jsx)(_,{}),mainClassName:"px-3 py-4 sm:px-6 sm:py-6 md:px-8 md:py-8 xl:px-10",rightHeader:(0,a.jsxs)("span",{className:"hidden h-8 min-w-0 items-center gap-2 rounded-full border border-slate-200 bg-white/70 px-3 text-xs font-medium text-slate-600 backdrop-blur md:inline-flex dark:border-slate-700 dark:bg-slate-900/70 dark:text-slate-300",children:[(0,a.jsx)("span",{className:"h-1.5 w-1.5 shrink-0 rounded-full bg-emerald-500"}),(0,a.jsx)("span",{className:"truncate",children:E})]}),mobileActions:(0,a.jsx)(v,{user:n,loading:l}),children:l?(0,a.jsx)(j,{featureCount:o.length}):(0,a.jsxs)("div",{className:"flex min-h-full w-full flex-col gap-6",children:[(0,a.jsxs)(w,{className:"relative flex min-h-48 flex-col justify-end overflow-hidden p-5 sm:min-h-56 sm:p-8 md:min-h-64 md:p-10",children:[(0,a.jsx)("div",{"aria-hidden":"true",className:"pointer-events-none absolute -right-20 -top-24 h-72 w-72 rounded-full bg-gradient-to-br from-sky-400/20 to-indigo-500/10 blur-3xl"}),(0,a.jsxs)("div",{className:"relative",children:[(0,a.jsx)("p",{className:"text-xs font-semibold uppercase tracking-[0.18em] text-slate-400 dark:text-slate-500",children:t("app.menu.dashboard")}),(0,a.jsx)("h2",{className:"mt-2 text-xl font-semibold tracking-tight sm:mt-3 sm:text-3xl md:text-4xl",children:n?t("app.dashboard.user",{email:n.email}):t("app.dashboard.guest")}),(0,a.jsx)("p",{className:"mt-2 max-w-2xl text-sm leading-relaxed text-slate-500 sm:mt-3 sm:text-base dark:text-slate-400",children:t("app.dashboard.subtitle")})]})]}),o.length>0&&(0,a.jsx)("div",{className:"grid flex-1 auto-rows-fr grid-cols-2 gap-2 sm:gap-4 md:grid-cols-2 xl:grid-cols-3",children:o.map(e=>(0,a.jsxs)("a",{href:e.href,className:"card group flex min-h-36 flex-col justify-between rounded-none p-3 text-sm transition hover:border-sky-300 hover:shadow-md sm:min-h-40 sm:p-6 sm:text-base dark:hover:border-sky-800 md:p-8",children:[(0,a.jsxs)("div",{className:"flex min-w-0 items-start justify-between gap-2 sm:gap-4",children:[(0,a.jsx)("span",{className:"font-semibold tracking-tight",children:t(e.labelKey)}),(0,a.jsx)("span",{className:"inline-flex h-8 w-8 shrink-0 items-center justify-center border border-slate-200 bg-slate-50 text-slate-500 transition-colors sm:h-9 sm:w-9 group-hover:border-sky-200 group-hover:bg-sky-50 group-hover:text-sky-600 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-400 dark:group-hover:border-sky-800 dark:group-hover:bg-sky-950 dark:group-hover:text-sky-400",children:(0,a.jsx)(B,{feature:e.key})})]}),e.descKey&&(0,a.jsx)("span",{className:"mt-4 flex items-end justify-between gap-4 text-sm leading-relaxed text-slate-500 dark:text-slate-400",children:(0,a.jsx)("span",{children:t(e.descKey)})})]},e.key))})]})})}var U=s(i(),1),G=document.getElementById("app");if(!G)throw new Error("elemen #app tidak tersedia untuk hidrasi");var L=window.__INITIAL_DATA__??{};(0,F.createRoot)(G).render((0,U.jsx)(T,{initial:L}));
