# Provider preflight and usage

Both Sarvam and Gemini credentials are PRESENT. The adapter accepts uppercase names and the existing mixed-case assignments in the local .env file. That file is ignored and restricted to its owner. Secret values were checked against generated outputs without printing them. No customer conversation, customer identifiers or actual provider keys belong in the logs. Only local synthetic data was used.

## Setup and remaining action

Use nano .env in the project root and set SARVAM_API_KEY and GEMINI_API_KEY privately if needed. Retrieve them from the [Sarvam console](https://dashboard.sarvam.ai/) and [AI Studio](https://aistudio.google.com/apikey). Never post keys in chat. The current blocker is [Gemini project quota](https://aistudio.google.com/rate-limit). Check the reset time and available gemini-3.1-flash-lite capacity. A 429 alone does not distinguish minute and daily limits. Do not purchase more quota without separate approval. The previous budget has only 59 Gemini reservations left for 71 missing rows, so a full retry also needs a revised authorization. Sarvam has no stream reservations left. Offline verification needs neither provider.

## Sarvam

The [official WebSocket reference](https://docs.sarvam.ai/api-reference/legacy/speech-to-text/transcribe/ws) labels this endpoint legacy. Actual authorized connections verified saaras:v4 via wss://api.sarvam.ai/speech-to-text/ws with Api-Subscription-Key, mode codemix, sample_rate 16000, input_audio_codec wav and flush_signal true. The documented model supports English and Indic speech including Hindi. The service sent real data messages with request IDs. Audio was base64 mono PCM16 WAV in 100 ms frames at wall-clock cadence. A flush message follows the recording. A bound on received frames, message size and idle waiting limits local accumulation. The adapter reads results after uploading, so its final observation includes buffering. It treats returned segments as local finals with file-level timing. It cannot certify native partial behavior, final acknowledgment, provider session limit, complete coverage or resumability. Reconnect requires a fresh session after identity loss. Endpointing, data and flush never justify progress. Provider errors stop the test. A forced close before flush produced a drop marker on a real connection.

The first handshake failed certificate validation. The verified certifi CA bundle fixed it without disabling TLS checks. Then 24 complete recordings totaling 66.026375 seconds succeeded. One more connection deliberately closed after 0.5 seconds. The [ledger](verification/p31/reservations.jsonl) conservatively counted all 26 attempts, 68.4794375 seconds including the failed handshake. At the [listed rate](https://www.sarvam.ai/api-pricing) of ₹0.49 per minute the duration estimate is ₹0.54 for audio actually sent, ₹0.56 on reserved duration. Limit ₹5 and 300 seconds. No invoice or billing rounding was verified.

## Gemini

An authenticated models list returned HTTP 200 and advertised generateContent for the selected stable text model. See [model](https://ai.google.dev/gemini-api/docs/models/gemini-3.1-flash-lite), [structured responses](https://ai.google.dev/gemini-api/docs/structured-output) and [pricing](https://ai.google.dev/gemini-api/docs/pricing). Flash-Lite supports the required schema on these short multilingual texts. The observed request latency was much higher than local single-view inference.

There were 66 generation attempts against an authorized ceiling of 125. Forty-nine returned validated decisions and committed outputs. Sixteen attempts ended in adapter 503 responses including transport timeouts. One provider 429 stopped the experiment at row 64. Rows 65–120 were never sent. There was no mock substitution. Recorded successful usage was 5392 input and 2526 output tokens. At $0.25 and $1.50 per million respectively, the successful-response estimate is $0.005137. Failed-call billing and free-tier credits are unknown. A conservative sizing estimate of 4000 input and 384 output tokens per attempt gives $0.197 for the entire 125-request allowance, below $0.50. Body byte and output-token bounds, exclusive ledger locking, explicit opt-in and usage validation enforce local limits. These estimates do not cap a provider invoice independently.

|Run|Evidence|
|---|---|
|First request and timeout|[Live 1](verification/p31/gemini-run.txt)|
|Resume and second timeout|[Live 2](verification/p31/gemini2.txt)|
|Remaining attempts through rate limit|[Live 3](verification/p31/gemini3.txt)|
|Sarvam|[Recognition](verification/p31/sarvam2.jsonl) and [forced interruption](verification/p31/disconnect.json)|

On 49 successes, generation round-trip p50/p95/p99 was 1199/4778/6323 ms. Event application through completed review took 1330/5218/6428 ms. Only 42 had binary labels. All 42 matched, with no S1 coverage and incomplete F2 coverage. This is a biased subset. [Matched metrics](verification/p31/metrics.md) show the same rows for all methods.
