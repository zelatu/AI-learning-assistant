import { useEffect } from "react";

export function usePageTitle(title: string) {
  useEffect(() => {
    document.title = `${title} | AI Learning Assistant`;
  }, [title]);
}
