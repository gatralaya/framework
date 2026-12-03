type Props = {
  onLogout: () => void;
};

export function TaskHeader({ onLogout }: Props) {
  return (
    <div className="mb-5 flex items-center justify-between">
      <h2 className="text-xl font-semibold tracking-tight">Tugas Saya</h2>
      <button
        onClick={onLogout}
        className="btn px-3 py-1.5 text-sm text-slate-600 hover:text-slate-900 dark:text-slate-400 dark:hover:text-white"
      >
        Keluar
      </button>
    </div>
  );
}
