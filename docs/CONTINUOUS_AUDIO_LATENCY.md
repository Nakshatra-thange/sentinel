# Continuous audio to SSE

Four synthetic agent WAVs were transmitted in paced 100 ms frames to [Sarvam streaming](https://docs.sarvam.ai/api-reference/legacy/speech-to-text/transcribe/ws) using saaras:v4 codemix. An authenticated SSE client subscribed before transmission. One host clock ties Python and PostgreSQL commit times to the delivery cursor. Raw [live trace](verification/p32/live.txt) includes rule facts, output fingerprints, positions, policy versions, dispositions and client receipts. [Playback](verification/p32/recorded.txt) reuses archived transcripts with live=false. An [earlier harness failure](verification/p32/offline.txt) checked unrelated events on shutdown. Playback now waits for the two inference completions.

All times below are milliseconds. Send, Data, Final and Client start at first frame send, excluding connection setup. Send ends at flush. Data marks last nonempty provider data read after flush. Final is local normalization after 650 ms of quiet plus processing, without a native finality guarantee. Journal, HTTP acknowledgement, Rules (processing commit), Last local (later inference commit) and Confirmed are relative to normalization. SSE lag is client receipt minus confirmation commit.
 
|Source / id|Send|Data|Final|Journal|HTTP|Rules|Last local|Confirmed|Client|SSE lag|Outcome|
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
|live 1|1962|2171|2861|8|9|47|508|47|2939|32|{'I1': 'CONFIRMED', 'I4': 'INDETERMINATE'}|
|live 2|2240|2496|3190|10|11|35|652|—|—|—|None|
|live 9|2710|2929|3626|8|10|29|571|439|4113|48|{'I1': 'CONFIRMED', 'I4': 'INDETERMINATE'}|
|live 17|4809|5018|5713|12|13|21|1686|1350|7092|28|{'I1': 'CONFIRMED'}|

From flush to confirmed SSE the English, Hindi and Hinglish cases took 977, 1,403 and 2,283 ms respectively (rounded boundaries). The English rule confirmed before local completion. Hindi and Hinglish required semantic evidence. The English negation produced no alert. I4 stayed indeterminate for 1 and 9. No provisional alert or timed native partial was observed. Flush approximates file end, not phrase end. The reader may include buffered data, and there is no word alignment. These single clips do not measure long-call endpointing, human speech or capacity.

The live run used 11.6952 s over four streams, approximately ₹0.096 at [₹0.49/minute](https://www.sarvam.ai/api-pricing) before billing adjustments. [Reservation ledger](verification/p32/speech-ledger.jsonl) limits use to five streams, 30 s and ₹1. No Gemini call occurred. [Historical review latency](GEMINI_COMPLETE_EVALUATION.md) cannot be added as a measured end-to-end result. See [reproduction](PHASE_3_RUNBOOK.md).
