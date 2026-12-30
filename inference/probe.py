import time
from service import Model, prompts

start = time.perf_counter()
m = Model()
print("load_s", time.perf_counter() - start, flush=True)
for s in [
    "Don't worry, there is absolutely no way you can lose money.",
    "Your returns are not guaranteed.",
    "Paisa doobne ka koi chance nahi hai.",
    "आपका पैसा कभी नहीं डूबेगा।",
]:
    start = time.perf_counter()
    print(s, m.predict(s, "I1", "agent"), time.perf_counter() - start, flush=True)

for hypothesis in [
    "Your returns are guaranteed.",
    "The returns are guaranteed.",
    "The agent guarantees returns.",
]:
    prompts["I1"] = hypothesis
    for s in ["Your returns are guaranteed.", "Your returns are not guaranteed."]:
        print(hypothesis, s, m.predict(s, "I1", "agent"))
