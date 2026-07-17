type SSEEvent = {
  event: string;
  data: string;
};

export function parseSSE(raw: string): SSEEvent[] {
  if (!raw || typeof raw !== "string") {
    return [];
  }

  return raw
    .split(/\n\n+/)
    .map((block) => block.trim())
    .filter(Boolean)
    .map((block) => {
      const event: SSEEvent = { event: "message", data: "" };

      block.split(/\n/).forEach((line) => {
        if (line.startsWith("event:")) {
          event.event = line.slice(6).trim();
        }
        if (line.startsWith("data:")) {
          event.data += line.slice(5).trim();
        }
      });

      return event;
    })
    .filter((event) => event.data);
}

export function collectAnswerFromSSE(raw: string): string {
  return parseSSE(raw).reduce((answer, event) => {
    try {
      const payload = JSON.parse(event.data);
      if (payload.response_type === "answer" && payload.content) {
        return answer + payload.content;
      }
    } catch {
      return answer;
    }

    return answer;
  }, "");
}
