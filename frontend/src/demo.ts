// Synthetic calls use the same authenticated HTTP contract as ordinary clients.
export async function startCorrection(
  post: (path: string, data: Record<string, unknown>) => Promise<any>,
) {
  const id = () => crypto.randomUUID();
  const source_id = "55555555-0000-4000-8000-000000000088",
    participant_id = id(),
    participants = [{ id: participant_id, role: "agent" }];
  const { tenant_id, conversation_id } = await post("conversations", {
    source_id,
    participants,
    categories: ["insurance"],
  });
  const start = Date.now() - 6000,
    stamp = (s: number) => new Date(start + 1000 * s).toISOString();
  const event = (
    sequence_number: number,
    event_type: string,
    payload: object,
  ) =>
    post("conversations/" + conversation_id + "/events", {
      schema_version: 1,
      event_id: id(),
      tenant_id,
      conversation_id,
      source_id,
      sequence_number,
      event_type,
      occurred_at: stamp(sequence_number),
      payload,
    });
  await event(1, "conversation.started", { participants });
  const turn = {
    utterance_id: id(),
    participant_id,
    role: "agent",
    language: "en",
    start_at: stamp(1),
    end_at: stamp(2),
  };
  await event(2, "transcript.partial", {
    ...turn,
    text: "Your returns are guaranteed.",
    revision: 1,
  });
  return {
    id: conversation_id,
    source: source_id,
    correct: async () => {
      await event(3, "transcript.finalized", {
        ...turn,
        text: "Your returns are not guaranteed.",
        revision: 2,
      });
      await event(4, "conversation.ended", {
        through: stamp(4),
        reason: "normal",
      });
    },
  };
}
