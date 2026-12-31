export interface Entry {
  name: string;
  path: string;
  kind: "file" | "dir";
  size: number;
  items: number;
}

export interface Listing extends Entry {
  entries: Entry[];
}

export interface FileContent extends Entry {
  content: string;
}

export function formatSize(bytes: number) {
  if (bytes < 1024) return `${bytes} byte`;
  const kb = (bytes / 1024).toLocaleString("vi-VN", {
    maximumFractionDigits: 1,
  });
  return `${kb} KB`;
}

/** path có phải là base hoặc nằm bên trong base không. */
export const isWithin = (path: string, base: string) =>
  path === base || path.startsWith(`${base}/`);
