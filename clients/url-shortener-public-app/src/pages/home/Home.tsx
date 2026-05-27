import { useEffect, useState } from "react";
import UrlForm from "../../components/home/UrlForm";
import HistoryList from "../../components/home/HistoryList";
import type { CreateShortLinkResponse } from "../../types/httpClients/urlShortenerPublicApiHttpClient";

const STORAGE_KEY = 'links_history';

export default function Home() {

  const [history, setHistory] = useState<CreateShortLinkResponse[]>([]);

  useEffect(() => {
    setHistory(getHistory());
  }, []);

  const onShortLinkCreatedHandler = (shortLink: CreateShortLinkResponse) => {
    setHistory((prev) => [shortLink, ...prev]);
    saveLink(shortLink);
  };

  return (
    <>
      <div className="text-center mb-12">
        <h1 className="text-4xl md:text-6xl font-extrabold text-slate-900 mb-6 tracking-tight">
          Url Shortener
        </h1>
      </div>
      <UrlForm onShortLinkCreated={onShortLinkCreatedHandler} />
      <HistoryList history={history} />
    </>
  )
}

export const saveLink = (link: CreateShortLinkResponse) => {
  const current = getHistory();
  const updated = [link, ...current];
  localStorage.setItem(STORAGE_KEY, JSON.stringify(updated));
};

export const getHistory = (): CreateShortLinkResponse[] => {
  try {
    const data = localStorage.getItem(STORAGE_KEY);
    if (!data) return [];
    return JSON.parse(data);
  } catch {
    return [];
  }
};