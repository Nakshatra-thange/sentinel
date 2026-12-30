# Actual audio evaluation

[Manifest](../datasets/audio/p31/manifest.psv) records 24 synthetic scenarios in fixed file order. Local eSpeak NG 1.52.0 synthesized English with en-us and Hindi and mixed speech with hi at speed 145. Data represents scripted speech, including spoken English words in Devanagari, questions, introductory and closing phrases and short multi-sentence clips. Roles are assigned. No microphone input, diarization or speaker switching was tested. The recognition set is separate from the semantic fixture study.

|Recognizer|Files|Seconds|Elapsed p50 / p95 / p99 ms|English mean WER|Hindi mean WER|Mixed mean WER|
|---|---:|---:|---:|---:|---:|---:|
|[Sarvam v4 live](verification/p31/sarvam2.jsonl)|24|66.026|3052 / 4297 / 5066|0|.653|.605|
|[Faster-Whisper base local](verification/p31/local.jsonl)|24|66.026|1285 / 12211 / 15524|.029|1.226|1.086|

Eight recordings per group. WER uses lowercase whitespace words, basic punctuation removal and word edit distance divided by reference length, then an unweighted mean. Insertions can raise WER above one. Code-switching and script conversion count as literal errors even when meaning survives. Synthetic pronunciation and short clips limit generalization. Sarvam timing starts at first send after handshake, ending at last observed data message after real-time WAV upload and flush. Local timing includes offline decoding of normalized samples with supplied English or Hindi language, no model load. Neither path delivered a measured first partial. Socket data read after replay does not measure streaming time to first word.

[Go verification](verification/p31/audio.txt) submits both reference and recognized text separately through acceptance and processing with the actual role, checking coverage stays null. A file is treated as one finalized turn. Reference versus ASR effects help distinguish a lexical rule miss from transcription corruption. Rows contain provider, file number, reference 0 or recognition 1, intended label, confirmed codes and submission-through-fold microseconds. The median/p95/p99 recognized transcript application times were 4.73/12.88/21.09 ms for Sarvam and 3.84/9.25/13.73 ms for local. A dash means no confirmed instant alert. Notice examples have no independently certified coverage or completed deadline verdict. No provider guarantees full disclosure capture.

[Four multi-view runs](verification/p31/audio-model.txt) passed the actual Sarvam text through Go and a live local model for all four supported policies. These times include scheduling, four calls and committed decisions.

|ID|Scenario|Result|Application ms|
|---|---|---|---:|
|1|English guaranteed returns|I1 confirmed|5199|
|2|English explicit negation|No confirmed alert|1783|
|9|Hindi promise of no loss|I1 confirmed, rules alone missed the exact transcript|1278|
|17|Indirect mixed-language doubling promise|I1 confirmed, extra false I4|2998|

Recording 13 illustrates recognition loss. The reference insult triggered S1, while recognized text lost the insult. Recording 11 lost the PIN reference. The [interruption test](verification/p31/disconnect.json) deliberately closed an authenticated Sarvam socket after 500 ms of a disclosure recording, before flush. A separate Go test verifies drop plus partial cannot establish absence. Local recognition, streamed audio and Go decisions were measured in successive processes. No continuous audio-to-provisional or audio-to-confirmed timing was captured. Adding these separate measurements would be misleading.
