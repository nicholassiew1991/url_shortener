import type { CreateShortLinkRequest, CreateShortLinkResponse } from "../types/httpClients/urlShortenerPublicApiHttpClient";

interface UrlShortenerPublicApiHttpClient {

  createShortLink(url: CreateShortLinkRequest): Promise<CreateShortLinkResponse>;

}

function createUrlShortenerPublicApiHttpClient(): UrlShortenerPublicApiHttpClient {

  const postJson = async <T,> (url: string, body: any): Promise<T> => {
    return fetch(
      url,
      {
        method: "POST",
        headers: {
          "Content-Type": "application/json"
        },
        body: JSON.stringify(body)
      }
    )
    .then(response => response.ok ? response.json() as Promise<T> : Promise.reject(new Error(`HTTP Request to POST ${url} failed with status ${response.status}`)));
  }

  return {
    createShortLink(body: CreateShortLinkRequest): Promise<CreateShortLinkResponse> {
      return postJson<CreateShortLinkResponse>("/api/v1/links", body);
    },
  }
}

const urlShortenerPublicApiHttpClient = createUrlShortenerPublicApiHttpClient();

export default urlShortenerPublicApiHttpClient;