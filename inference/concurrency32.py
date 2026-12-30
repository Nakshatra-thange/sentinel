"""Isolate warm CPU graph execution from queue and tokenizer costs."""

from concurrent.futures import ThreadPoolExecutor
import time
import numpy as np
from service import Model, prompts


def main():
    m = Model()
    tokens = [
        m.tokenizer.encode(
            f"Could you repeat your question please, turn {i}?", prompts["S1"]
        )
        for i in range(48)
    ]

    def batch(rows):
        length = max(len(r.ids) for r in rows)

        def field(r, k):
            data = {
                "input_ids": r.ids,
                "attention_mask": r.attention_mask,
                "token_type_ids": r.type_ids,
            }[k]
            return data + [0] * (length - len(data))

        return m.session.run(
            None,
            {
                v.name: np.asarray([field(r, v.name) for r in rows], dtype=np.int64)
                for v in m.session.get_inputs()
            },
        )[0]

    singles = [[r] for r in tokens]
    groups = [tokens[i : i + 4] for i in range(0, len(tokens), 4)]
    batch(groups[0])
    with ThreadPoolExecutor(2) as pool:
        cases = [
            ("serial", lambda: list(map(batch, singles))),
            ("two", lambda: list(pool.map(batch, singles))),
            ("batch4", lambda: list(map(batch, groups))),
        ]
        reference = None
        for run in range(3):
            for name, fn in cases[run:] + cases[:run]:
                start = time.perf_counter()
                y = np.concatenate(fn())
                rate = len(tokens) / (time.perf_counter() - start)
                if reference is None:
                    reference = y
                np.testing.assert_allclose(y, reference, atol=1e-4, rtol=1e-4)
                print(run, name, round(rate, 2), flush=True)


if __name__ == "__main__":
    main()
