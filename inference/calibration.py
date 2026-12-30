"""Small separate development diagnostic. Never fit thresholds here."""

from pathlib import Path
from service import Model

model = Model()
errors = []
for line in Path("datasets/fixtures/semantic-calibration.psv").read_text().splitlines():
    key, policy, language, label, text = line.split("|")
    prediction, scores = model.predict(text, policy, "agent")
    errors.append((scores[0] - int(label)) ** 2)
    print(key, policy, language, label, prediction, scores[0])
print("n", len(errors), "raw_entailment_mse", sum(errors) / len(errors))
