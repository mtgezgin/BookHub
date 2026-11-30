import type { DocNode } from "../lib/reviewDoc";

/**
 * TEST YARDIMCISI: düz metinden inceleme belgesi. Her satır bir paragraf; spoiler ise bütün metin
 * işaretli. Sunucunun bir incelemeyle birlikte gönderdiği `doc` alanını test verisinde kurmak için.
 *
 * Üretim kodunda karşılığı yok (#141): sunucu belgeyi her zaman gönderir, arayüz düz metinden çevirmez.
 */
export function plainDoc(body: string, spoiler = false): DocNode {
  const marks = spoiler ? [{ type: "spoiler" }] : undefined;
  const content = body.split("\n").map((line): DocNode =>
    line === "" ? { type: "paragraph" } : { type: "paragraph", content: [{ type: "text", text: line, ...(marks && { marks }) }] },
  );
  return { type: "doc", content };
}
