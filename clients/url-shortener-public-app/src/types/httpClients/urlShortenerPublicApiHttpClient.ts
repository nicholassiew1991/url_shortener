export interface CreateShortLinkRequest {
  url: string;
}

export interface CreateShortLinkResponse {
  id: number;
  code: string;
  url: string;
  created_datetime: string;
}