type Props = {
  onLogout: () => void;
};

export function TaskHeader({ onLogout }: Props) {
  return (
    <div className="flex items-center justify-between mb-4">
      <h2 className="text-lg font-bold">Tugas Saya</h2>
      <button onClick={onLogout} className="btn">
        Keluar
      </button>
    </div>
  );
}
