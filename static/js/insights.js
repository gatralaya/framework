import{a as d}from"./chunks/docs-chunk-U65FP7VD.js";import{a as A}from"./chunks/docs-chunk-26AV6YWI.js";import{a as E}from"./chunks/docs-chunk-TU4DNYOB.js";import{e as j,f as $}from"./chunks/docs-chunk-4WB4Z4MA.js";import{H as M,J as U,a as ia,b as na,c as W,d as s,e as b,f as L}from"./chunks/docs-chunk-BRJ7RVC7.js";import{d as p}from"./chunks/docs-chunk-HCFLTLHF.js";var K=p(na());var n=p(ia());var G=`# Panduan Ringkasan

Ringkasan Workspace menampilkan kondisi task yang aktif dalam workspace yang
sedang dipilih. Semua angka snapshot dan metrik tim hanya berasal dari workspace
tersebut dan dapat dilihat oleh anggota aktif serta owner.

## Memilih workspace dan periode

- Gunakan pemilih workspace di bagian atas halaman untuk berpindah proyek.
- Pilihan **7 hari**, **14 hari**, dan **30 hari** dihitung mundur dari waktu
  permintaan dalam UTC.
- Pilih **Kustom**, lalu isi tanggal mulai dan tanggal akhir untuk rentang
  khusus. Tanggal akhir tidak boleh mendahului tanggal mulai.

## Membaca snapshot

- **Task aktif** menghitung seluruh task belum diarsipkan.
- **Belum ditugaskan** menghitung task aktif yang tidak memiliki penanggung
  jawab.
- **Terlambat** menghitung task aktif yang belum selesai dan tenggatnya telah
  lewat.
- Daftar menurut status menampilkan jumlah task aktif pada setiap status
  workflow workspace.

Task yang diarsipkan tidak dihitung pada snapshot. Angka ini tidak membuat
peringkat atau penilaian performa individu.

## Membaca metrik historis

- **Throughput** menghitung task yang pertama kali berpindah dari status belum
  selesai ke status selesai dalam periode. Membuka kembali lalu menyelesaikan
  lagi sebuah task tidak dihitung dua kali.
- **Waktu siklus median** dihitung dari perubahan pertama dari Todo ke status
  aktif, lalu perubahan penyelesaian pertama yang terjadi dalam periode.
  Subtask dihitung sebagai task tersendiri.
- Jika riwayat belum tersedia atau tidak ada task yang memenuhi syarat,
  halaman menampilkan keadaan belum tersedia atau kosong, bukan nol yang
  menyiratkan performa terukur.
- Waktu **Proyeksi terakhir diperbarui** menunjukkan kapan pemrosesan latar
  belakang berhasil memperbarui metrik. Jika pembaruan tertinggal, halaman
  menandainya sebagai data belum mutakhir.
`;var B=`# Overview Guide

Workspace Overview shows the active task state in the currently selected
workspace. All snapshot and team metrics are scoped to that workspace and are
available to active members and owners.

## Selecting a workspace and period

- Use the workspace picker at the top of the page to switch projects.
- **7 days**, **14 days**, and **30 days** are counted backward from the
  request time in UTC.
- Choose **Custom**, then enter start and end dates for a custom range. The end
  date cannot precede the start date.

## Reading the snapshot

- **Active tasks** counts every task that is not archived.
- **Unassigned** counts active tasks that have no assignee.
- **Overdue** counts unfinished active tasks whose due time has passed.
- Tasks by status shows the active task count for each workflow status in the
  workspace.

Archived tasks are excluded from the snapshot. These values do not create
individual rankings or performance assessments.

## Reading historical metrics

- **Throughput** counts tasks that first moved from an unfinished status to a
  done status during the period. Reopening and completing a task again does not
  count it twice.
- **Median cycle time** is measured from the first change from Todo to an active
  status, then to the first completion that occurs in the period. Subtasks are
  counted as separate tasks.
- If history is unavailable or no task qualifies, the page shows an unavailable
  or empty state rather than zero as an implication of measured performance.
- **Projection last updated** shows when background processing successfully
  refreshed the metrics. If the projection is behind, the page identifies it as
  stale data.
`;var C=p(b());function D(){return(0,C.jsx)("section",{"aria-label":s("insights.manual.title"),className:"p-4",children:(0,C.jsx)(E,{content:W()==="en"?B:G,emptyLabel:s("insights.manual.empty"),compact:!0})})}async function R(t){let i=await fetch(t,{credentials:"include"}),l=await i.json().catch(()=>({}));if(!i.ok)throw new Error(l.error||"Request failed");return l}async function O(t){return R(`/${t}/api/workspaces`)}async function q(t,i){return R(`/${t}/api/tasks/groups?workspace_id=${encodeURIComponent(i)}`)}async function J(t,i,l,y="",v=""){let m=new URLSearchParams({workspace_id:i,preset:l});return l==="custom"&&(m.set("start",y),m.set("end",v)),R(`/${t}/api/insights?${m.toString()}`)}var a=p(b());function N(t){return new URL(window.location.href).searchParams.get(t)??""}function I(t){let i=new Date(t);return Number.isNaN(i.getTime())?t:i.toLocaleDateString()}function da(t){if(!t)return"0";let i=Math.floor(t/86400),l=Math.floor(t%86400/3600);return i>0?`${i}d ${l}h`:l>0?`${l}h`:`${Math.floor(t/60)}m`}function z(){let[t,,i]=j(),[l,y]=(0,n.useState)([]),[v,m]=(0,n.useState)(!0),[k,_]=(0,n.useState)(N("workspace")),[H,Q]=(0,n.useState)([]),[o,P]=(0,n.useState)(null),[c,X]=(0,n.useState)(N("preset")||"7d"),[u,Y]=(0,n.useState)(N("start")),[h,Z]=(0,n.useState)(N("end")),[S,f]=(0,n.useState)(!0),[T,x]=(0,n.useState)("");(0,n.useEffect)(()=>{t&&window.location.pathname==="/insights"&&window.history.replaceState(null,"",`/${t.email}/insights${window.location.search}`)},[t]),(0,n.useEffect)(()=>{if(i)return;if(!t?.email){m(!1),f(!1);return}let e=!1;return m(!0),O(t.email).then(r=>{if(e)return;let g=r.workspaces??[];y(g),_(w=>w&&g.some(ra=>ra.id===w)?w:g[0]?.id??""),m(!1)}).catch(r=>{e||(y([]),_(""),m(!1),x(r instanceof Error?r.message:s("insights.error_load")),f(!1))}),()=>{e=!0}},[t?.email,i]),(0,n.useEffect)(()=>{if(i||v)return;if(!t?.email||!k){f(!1);return}if(c==="custom"&&(!u||!h||h<u)){f(!1),x(""),P(null);return}let e=!1;return f(!0),x(""),Promise.all([J(t.email,k,c,u,h),q(t.email,k)]).then(([r,g])=>{e||(P(r),Q(g.groups??[]))}).catch(r=>{e||(P(null),x(r instanceof Error?r.message:s("insights.error_load")))}).finally(()=>{e||f(!1)}),()=>{e=!0}},[t?.email,i,v,k,c,u,h]);let aa=(0,n.useMemo)(()=>l.find(e=>e.id===k),[l,k]),ea=e=>{_(e);let r=new URL(window.location.href);r.searchParams.set("workspace",e),window.history.replaceState(null,"",r.toString())},ta=e=>{X(e);let r=new URL(window.location.href);r.searchParams.set("preset",e),e!=="custom"&&(r.searchParams.delete("start"),r.searchParams.delete("end")),window.history.replaceState(null,"",r.toString())},sa=c!=="custom"||!!u&&!!h&&h>=u;return(0,a.jsx)(U,{title:(0,a.jsx)(M,{children:s("insights.title")}),username:t?.email,navPath:"/insights",contentClassName:"max-w-6xl",mainClassName:"px-3 py-4 sm:px-6 sm:py-6",headerTrailing:(0,a.jsx)($,{user:t,loading:i}),rightPanel:(0,a.jsx)(D,{}),headerActions:(0,a.jsx)(A,{workspaces:l,active:aa,onSelect:ea}),children:(0,a.jsxs)("div",{className:"space-y-4",children:[(0,a.jsxs)("div",{className:"flex flex-wrap items-end gap-2",role:"group","aria-label":s("insights.period.label"),children:[["7d","14d","30d","custom"].map(e=>(0,a.jsx)(L,{variant:c===e?"primary":"secondary","aria-pressed":c===e,onClick:()=>ta(e),children:s(`insights.period.${e}`)},e)),c==="custom"&&(0,a.jsxs)(a.Fragment,{children:[(0,a.jsxs)("label",{className:"text-sm",children:[(0,a.jsx)("span",{className:"mb-1 block",children:s("insights.period.start")}),(0,a.jsx)("input",{type:"date",value:u,onChange:e=>{Y(e.target.value);let r=new URL(window.location.href);r.searchParams.set("start",e.target.value),window.history.replaceState(null,"",r.toString())},"aria-label":s("insights.period.start"),className:"border border-slate-300 bg-white px-3 py-2 dark:border-slate-700 dark:bg-slate-950"})]}),(0,a.jsxs)("label",{className:"text-sm",children:[(0,a.jsx)("span",{className:"mb-1 block",children:s("insights.period.end")}),(0,a.jsx)("input",{type:"date",value:h,onChange:e=>{Z(e.target.value);let r=new URL(window.location.href);r.searchParams.set("end",e.target.value),window.history.replaceState(null,"",r.toString())},"aria-label":s("insights.period.end"),className:"border border-slate-300 bg-white px-3 py-2 dark:border-slate-700 dark:bg-slate-950"})]})]})]}),c==="custom"&&!sa&&(0,a.jsx)(d,{role:"alert",className:"p-4 text-sm text-red-700 dark:text-red-300",children:s("insights.period.invalid")}),S&&(0,a.jsx)("div",{role:"status","aria-busy":"true","aria-label":s("insights.loading"),className:"grid gap-3 sm:grid-cols-2 lg:grid-cols-4",children:[0,1,2,3].map(e=>(0,a.jsx)(d,{className:"h-28 animate-pulse bg-slate-200 dark:bg-slate-800"},e))}),!S&&T&&(0,a.jsx)(d,{role:"alert",className:"p-4 text-sm",children:T}),!S&&!T&&o&&(0,a.jsxs)(a.Fragment,{children:[(0,a.jsxs)("div",{className:"grid gap-3 sm:grid-cols-2 lg:grid-cols-4",children:[(0,a.jsxs)(d,{className:"p-4",children:[(0,a.jsx)("p",{className:"text-sm text-slate-500 dark:text-slate-400",children:s("insights.snapshot.active")}),(0,a.jsx)("p",{className:"mt-2 text-3xl font-semibold",children:o.snapshot.active_total})]}),(0,a.jsxs)(d,{className:"p-4",children:[(0,a.jsx)("p",{className:"text-sm text-slate-500 dark:text-slate-400",children:s("insights.snapshot.unassigned")}),(0,a.jsx)("p",{className:"mt-2 text-3xl font-semibold",children:o.snapshot.unassigned_total})]}),(0,a.jsxs)(d,{className:"p-4",children:[(0,a.jsx)("p",{className:"text-sm text-slate-500 dark:text-slate-400",children:s("insights.snapshot.overdue")}),(0,a.jsx)("p",{className:"mt-2 text-3xl font-semibold",children:o.snapshot.overdue_total})]}),(0,a.jsxs)(d,{className:"p-4",children:[(0,a.jsx)("p",{className:"text-sm text-slate-500 dark:text-slate-400",children:s("insights.metrics.throughput")}),(0,a.jsx)("p",{className:"mt-2 text-3xl font-semibold",children:o.throughput})]})]}),(0,a.jsxs)("div",{className:"grid gap-3 lg:grid-cols-2",children:[(0,a.jsxs)(d,{className:"p-4",children:[(0,a.jsx)("h2",{className:"font-semibold",children:s("insights.status.title")}),Object.keys(o.snapshot.status_counts).length===0?(0,a.jsx)("p",{className:"mt-3 text-sm text-slate-500",children:s("insights.empty")}):(0,a.jsx)("dl",{className:"mt-3 space-y-2",children:Object.entries(o.snapshot.status_counts).map(([e,r])=>{let g=H.find(w=>w.id===e)?.name??e;return(0,a.jsxs)("div",{className:"flex justify-between gap-3 border-b border-slate-200 pb-2 last:border-0 dark:border-slate-800",children:[(0,a.jsx)("dt",{className:"text-sm",children:g}),(0,a.jsx)("dd",{className:"font-semibold",children:r})]},e)})})]}),(0,a.jsxs)(d,{className:"p-4",children:[(0,a.jsx)("h2",{className:"font-semibold",children:s("insights.metrics.cycle")}),o.cycle_task_count===0?(0,a.jsx)("p",{className:"mt-3 text-sm text-slate-500",children:s("insights.history.empty")}):(0,a.jsxs)(a.Fragment,{children:[(0,a.jsx)("p",{className:"mt-2 text-3xl font-semibold",children:da(o.cycle_median_seconds)}),(0,a.jsx)("p",{className:"mt-2 text-sm text-slate-500",children:s("insights.metrics.cycle_count",{count:String(o.cycle_task_count)})})]})]})]}),(0,a.jsxs)(d,{className:"p-4 text-sm text-slate-600 dark:text-slate-300",children:[(0,a.jsx)("p",{children:s("insights.period.summary",{start:I(o.period.start),end:I(o.period.end)})}),(0,a.jsx)("p",{className:"mt-2",children:s("insights.throughput.definition")}),(0,a.jsx)("p",{className:"mt-1",children:s("insights.cycle.definition")}),o.history_available?o.projection_updated_at?(0,a.jsx)("p",{className:"mt-2",children:s("insights.projection.updated",{date:I(o.projection_updated_at)})}):null:(0,a.jsx)("p",{className:"mt-2 font-medium",children:s("insights.history.not_available")})]})]})]})})}var F=p(b()),V=document.getElementById("app");if(!V)throw new Error("elemen #app tidak tersedia untuk hidrasi");(0,K.createRoot)(V).render((0,F.jsx)(z,{}));
