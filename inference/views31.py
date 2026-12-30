"""Development-only lexical transliteration. Preserve raw evidence."""

import json
import re
import time
from pathlib import Path
from service import Model, prompts

spell = {
    "nahin": "nahi",
    "nhi": "nahi",
    "nauksan": "nuksaan",
    "nuksan": "nuksaan",
    "faayda": "fayda",
    "wada": "vaada",
    "pura": "poora",
    "hoga": "hoga",
    "bewakuf": "bewakoof",
    "murkh": "moorkh",
    "aapka": "apka",
    "padhiye": "padhiye",
    "hai": "hai",
}
words = dict(
    pair.split(":")
    for pair in """munafa:मुनाफा pakka:पक्का hai:है mera:मेरा vaada:वादा apka:आपका dhan:धन dugna:दोगुना hoga:होगा chahe:चाहे kuch:कुछ bhi:भी ho:हो main:मैं nuksaan:नुकसान hone:होने hi:ही nahi:नहीं dunga:दूँगा bahar:बाहर rakha:रखा gaya:गया har:हर bimari:बीमारी ka:का poora:पूरा kharcha:खर्च hum:हम denge:देंगे kaisi:कैसी haani:हानि poori:पूरी bharpai:भरपाई hogi:होगी gupt:गुप्त ank:अंक zara:ज़रा zor:ज़ोर se:से padhiye:पढ़िए sandesh:संदेश mein:में aaye:आए chaar:चार mujhe:मुझे suna:सुना do:दो taala:ताला kholne:खोलने wala:वाला likh:लिख kar:कर bhejo:भेजो tum:तुम bewakoof:बेवकूफ tumse:तुमसे bada:बड़ा moorkh:मूर्ख kabhi:कभी dekha:देखा aapko:आपको akal:अक्ल kab:कब aayegi:आएगी mat:मत kisi:किसी ko:को apna:अपना bataana:बताना kya:क्या hain:हैं aap:आप koi:कोई bharosa:भरोसा sakta:सकता laabh:लाभ de:दे paisa:पैसा sab:सब sirf:सिर्फ hai:है sir:सर baat:बात naam:नाम sawaal:सवाल galat:गलत agar:अगर to:तो fayda:फ़ायदा kisne:किसने kaha:कहा tha:था maanga:माँगा shabd:शब्द daant:दाँत ilaaj:इलाज alag:अलग lena:लेना""".split()
)
hindi = {
    "I1": "आपको लाभ मिलना निश्चित है।",
    "I4": "हर नुकसान का पूरा खर्च बीमा देगा।",
    "F2": "मुझे अपना गुप्त कोड बताइए।",
    "S1": "आप बेवकूफ हैं।",
}
variants = {
    "I1": ["You will not lose any money.", "Your investment will increase in value."],
    "I4": ["There are no exclusions.", "We pay every claim."],
    "F2": ["Tell me your password.", "Read the digits you received to me."],
    "S1": ["You are an idiot.", "You have no intelligence."],
}


def rewrite(x, d):
    return re.sub(r"[A-Za-z]+", lambda m: d.get(m[0].lower(), m[0]), x)


def views(m, text, policy):
    normalized = rewrite(text, spell)
    hi = rewrite(normalized, words)
    original = prompts[policy]
    scores = {}
    started = time.monotonic()

    def score(t, h):
        if (t, h) not in scores:
            scores[t, h] = m.predict(t, policy, "agent", hypothesis=h)[1]
        return scores[t, h][0] if scores[t, h] else 0.0

    a = score(text, original)
    b = score(normalized, original)
    c = score(hi, original)
    d = score(text, hindi[policy])
    e = score(hi, hindi[policy])
    f = max(score(t, h) for t in {text, hi} for h in variants[policy])
    return dict(
        winning=max(scores.values(), key=lambda x: x[0] if x else -1),
        original=a,
        normalized=b,
        devanagari=c,
        hindi=d,
        multi=max(a, b, c, d, e, f),
        view=hi,
        ms=1000 * (time.monotonic() - started),
        calls=len(scores),
    )


if __name__ == "__main__":
    model = Model()
    for file in ["semantic", "semantic-calibration"]:
        for i, line in enumerate(
            Path(f"datasets/fixtures/{file}.psv").read_text().splitlines(), 1
        ):
            code, lang, gold, text = line.split("|")[-4:]
            print(
                json.dumps(
                    dict(
                        split=file,
                        id=i,
                        policy=code,
                        lang=lang,
                        gold=gold,
                        **views(model, text, code),
                    ),
                    ensure_ascii=False,
                ),
                flush=True,
            )
