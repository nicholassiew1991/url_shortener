import type { CreateShortLinkResponse } from "../../types/httpClients/urlShortenerPublicApiHttpClient";

interface HistoryListProps {
  history: CreateShortLinkResponse[];
}

export default function HistoryList({ history }: HistoryListProps) {
  return history.length === 0 ? null : (
    <div className="mt-12 space-y-8 animate-fade-in">
      <div className="flex items-center justify-between">
        <h2 className="text-2xl font-bold text-slate-800">History</h2>
        <span className="text-sm font-medium text-slate-500 bg-slate-100 px-3 py-1 rounded-full">
          {history.length} Total
        </span>
      </div>

      <div className="grid gap-4 md:grid-cols-1 lg:grid-cols-2">
        {history.map((item) => (
          <div key={item.id} className="bg-white p-6 rounded-2xl shadow-sm border border-slate-100 flex flex-col justify-between hover:shadow-md transition-shadow group">
            <div className="mb-4">
              <div className="flex items-start justify-between mb-2">
                <h4 className="font-bold text-slate-800 line-clamp-1">
                  <a href={`${window.location.origin}/${item.code}`} target="_blank" className="text-indigo-600 font-semibold hover:underline">
                    {item.code}
                  </a>
                </h4>
                <span className="text-xs text-slate-400 whitespace-nowrap ml-2">
                  {new Date(item.created_datetime).toLocaleDateString()}
                </span>
              </div>
              <p className="text-sm text-slate-500 truncate mb-4">{item.url}</p>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};
