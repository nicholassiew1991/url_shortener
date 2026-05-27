import { useState } from "react";
import urlShortenerPublicApiHttpClient from "../../httpClients/urlShortenerPublicApiHttpClient";
import type { CreateShortLinkResponse } from "../../types/httpClients/urlShortenerPublicApiHttpClient";

interface HistoryListProps {
  onShortLinkCreated: (shortLink: CreateShortLinkResponse) => void;
}

export default function UrlForm({ onShortLinkCreated }: HistoryListProps) {

  const [url, setUrl] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  const validateFormInput = async (inputUrl: string) => {

    setUrl(inputUrl);

    if (!validateUrl(inputUrl)) {
      setError("Invalid URL.");
      return;
    }

    setError("");
  }

  const handleSubmit = async (e: React.SubmitEvent) => {
    e.preventDefault();

    try {
      const result = await urlShortenerPublicApiHttpClient.createShortLink({ url: url });
      onShortLinkCreated(result);
      setUrl('');
    } catch (err) {
      setError('Failed to generate short URL. Please try again.');
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="bg-white rounded-2xl shadow-xl p-6 md:p-8 border border-slate-100">
      <form onSubmit={handleSubmit} className="space-y-4">
        <div>
          <div className="relative group">
            <input
              type="text"
              id="url"
              value={url}
              onChange={(e) => validateFormInput(e.target.value)}
              placeholder="Enter long URL here"
              className="w-full px-5 py-4 bg-slate-50 border-2 border-slate-100 rounded-xl focus:border-indigo-500 focus:bg-white outline-none transition-all text-slate-800 placeholder:text-slate-400"
              required
            />
            {loading && (
              <div className="absolute right-4 top-1/2 -translate-y-1/2">
                <div className="animate-spin rounded-full h-5 w-5 border-2 border-indigo-600 border-t-transparent"></div>
              </div>
            )}
          </div>
        </div>

        {error && <p className="text-red-500 text-sm mt-2">{error}</p>}

        <button
          type="submit"
          disabled={ loading || !url || error !== "" }
          className="w-full bg-indigo-600 hover:bg-indigo-700 disabled:bg-indigo-300 text-white font-bold py-4 px-6 rounded-xl transition-all transform hover:-translate-y-0.5 active:translate-y-0 shadow-lg shadow-indigo-200"
        >
          Shorten URL
        </button>
      </form>
    </div>
  )
}

function validateUrl(url: string): boolean {
  try {
    const u = new URL(url);
    return u.protocol === "http:" || u.protocol === "https:";
  } catch {
    return false;
  }
}