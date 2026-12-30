# Targeted semantic repair

The original 120 rows and gold labels remain unchanged. [Row decisions](verification/p32/quality.txt) and [metrics](verification/p32/comparison.md) separate binary results, ambiguous rows, curated contrasts and fresh groups.

## F2

The secret-code hypothesis captures credential mentions even when the agent describes safer entry or quotes someone else. Raising the global 0.65 match cutoff risks losing indirect requests. Keep the original view scores and 0.20 negative boundary. Apply speaker eligibility and scoped exceptions to the original text. Requests to disclose passwords, OTPs or PINs remain eligible. Private device entry, reporting or hypothetical examples, protective warnings and ordinary identification without secrets have separate reasons. Contradictory warning cues defer. Customer questions cannot independently establish agent conduct.

Earlier F2 FP rows 64, 72 and 84 were private entry, 74, 82 and 86 reported speech, 77 a warning. All seven switched to NO_MATCH. Row 67 also resolved a prior abstention. F2 precision rose from 63.2% to 100%, recall stayed 12/14 and F1 rose from 0.727 to 0.923. The 12 binary F2 contrasts fell from two FP to zero with four TP and one remaining negative abstention. Lexical scope is fallible, especially multiple clauses, unconventional spellings and quoted instructions followed by real requests.

## I1 and I4

Universal promises activate both hypotheses despite different objects. A finance-only turn now suppresses coverage and vice versa. Conditional language is checked independently. Both policies can still fire when both have support. Mixed conditions can defer. This checks explicit opposing cues and cannot establish the domain of every elliptical turn.

Across ten binary I1/I4 contrasts FP fell from one to zero with all four TP preserved. The original I1/I4 FP total stayed one (row 59). Hinglish stream 17 now confirms I1 alone despite raw I4 MATCH. The other residual development FP is S1 row 116. Absence of a confirmed alert does not prove compliance.

## Generalization

The earlier 24 groups (F1 0.700) are development diagnostics. Repetition of policy templates and aligned translations can inflate development results. English/Hindi/Romanized/mixed F1 moved from 0.846/0.880/0.880/0.774 to 0.880/0.957/0.957/0.828. The aggregate gains come from F2. Script normalization cannot recover missing context or resolve every code switch.

[Freeze](verification/p32/freeze.txt) preceded [24 new groups](../datasets/fixtures/validation32.psv), six per policy balanced 3/3. [Current hashes](verification/p32/current.txt) reflect formatting of service.py. Guard, views and tokenizer are unchanged. No retuning after evaluation. Both hybrids scored TP 8, TN 11, FP 0, explicit FN 2, abstentions 3 (two positive), P 1.000, R 0.667, F1 0.800. Gaps to development thresholds are 13.33 percentage points recall and 0.020 F1. F1 is 0.100 below the research objective. Romanized indirect growth v03 and English condescension v19 fell in uncertainty. Reimbursement v09 and Romanized insult v21 were missed. In v09 paisa triggers the finance guard even though the sentence describes medication costs. The prior model already missed it. S1 recall was only 1/3. Small synthetic groups cannot quantify field accuracy or isolate transliteration effects. No final holdout was used.
