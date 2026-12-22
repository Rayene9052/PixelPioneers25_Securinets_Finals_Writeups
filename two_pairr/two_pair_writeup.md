# Two Pair — Writeup

**Event:** Securinets Finals
**Category:** Crypto / Misc chain
**Flag format:** `Securinets{...}`

Two services, one container, one shared secret. The name "Two Pair" is a double pun: the poker *favored hand* is **TWO_PAIR**, and the challenge is literally a **pair** of coupled services that you have to solve together.

Remote endpoints:

```
ncat --ssl <instance-id>-chall.finals-inst.securinets.tn 443    # crypto service  (container :1001)
ncat --ssl <instance-id>-poker.finals-inst.securinets.tn 443    # poker  service  (container :1002)
```

---

## 1. Infrastructure — how the two services are wired

From `docker-compose.yml` / `Dockerfile` / `entrypoint.sh`, both services run **in the same container, under the same user, sharing the same filesystem**:

```sh
socat ... TCP-LISTEN:1001 EXEC:"python3 /home/ctf/chall/main.py"        &  # crypto
socat ... TCP-LISTEN:1002 EXEC:"python3 /home/ctf/poker_core/main.py"   &  # poker
```

The crucial detail: **both `chall/seeder.py` and `poker_core/seeder.py` are byte-for-byte identical** and point at the *same two files in `/tmp`*:

```python
temp_dir = tempfile.gettempdir()          # /tmp
SEED_FILE = os.path.join(temp_dir, "poker_seed.bin")
USED_FILE = os.path.join(temp_dir, "poker_seed.used")
```

So anything the crypto service writes as a "seed" is read back by the poker service. That shared file is the bridge between the two challenges.

---

## 2. The crypto service (`chall/`)

`chall/core.py` is a textbook RSA-512×2 keygen:

```python
self.e   = 0x10001
self.p   = getPrime(512); self.q = getPrime(512)
self.phi = (p-1)*(q-1)
self.n   = p*q
self.d   = pow(e, -1, phi)

def leak(self):            return self.p + 67*self.q**2
def encrypt(self, m):      return pow(m, self.e, self.n)
```

`chall/main.py` ties the two halves together — **the private exponent `d` is used as the poker seed and written to the shared file**:

```python
self.core = ChallengeCore()
self.seed = self.core.d          # <-- d IS the poker RNG seed
write_seed(self.seed)            # <-- writes d to /tmp/poker_seed.bin

def run(self):
    print(f"Public Key: {self.core.n}, {self.core.e}")
    enc = self.core.encrypt(self.seed)
    print(f"CT: {enc}")
    print(f"Some food for thought: {self.core.leak()}")
    print(f"debug: {self.core.d}")   # TODO: remove   <-- !!!
```

### Intended crypto path
You are given:

- `n = p·q`
- `L = p + 67·q²`  (the "food for thought")

Substituting `p = n/q` gives a single-variable cubic with one positive integer root:

```
67·q³ − L·q + n = 0
```

Solve that cubic for the integer `q`, recover `p = n // q`, then `phi = (p-1)(q-1)` and `d = pow(e, -1, phi)`. (You could also just decrypt `CT`, since `CT = d^e mod n`, once you have `d`/`phi`.)

### Unintended (actual) path — `d` is leaked outright
The line left in "for debugging":

```python
print(f"debug: {self.core.d}")   #TODO: remove
```

prints `d` directly. **No crypto needed at all** — you just read `d` off the socket. That is the `d` referenced in `sol.py`.

Either way, the point of this service is: **you walk away knowing `d`**, and connecting *also wrote `d` into the shared seed file*.

---

## 3. The poker service (`poker_core/`)

`poker_core/main.py` builds the table with `seed=get_seed()`:

```python
CONFIG = ChallengeConfig(
    seed=get_seed(),
    favored_hand=getattr(HandRank, "TWO_PAIR"),
    multiplier=100,
    flag=FLAG,
)
```

`get_seed()` is the other side of the bridge:

```python
def get_seed():
    current_seed = read_int(SEED_FILE)      # what crypto just wrote = d
    last_used    = read_int(USED_FILE)
    if current_seed == 0 or current_seed == last_used:
        seed = int.from_bytes(os.urandom(32), "big")   # fresh random
        ...
    else:
        seed = current_seed                 # <-- reuses d exactly once
        atomic_write_int(USED_FILE, seed)
    return seed
```

So the first poker connection *after* a crypto connection gets **`seed = d`**; after that, `USED_FILE == d` and future connections fall back to `os.urandom`. This is the whole trick: the "random" shuffle is seeded with a value we know.

### The RNG is fully predictable
`cards.py` shuffles with a plain `random.Random(seed)` Fisher–Yates:

```python
def shuffled_deck(rng):
    deck = list(range(52))
    for i in range(51, 0, -1):
        j = rng.randint(0, i)
        deck[i], deck[j] = deck[j], deck[i]
    return deck
```

`table.py` creates `self.rng = random.Random(config.seed)` and draws one `shuffled_deck` per hand. The *only* player input affecting the deal is `cut_index` (a rotation of the already-fixed shuffle, `_deal`). **Since we know `seed = d`, we can reproduce the exact deck for every hand in advance and try all 52 cuts offline.**

### The payout / win mechanic
- Start with **1,000 chips**; goal **1,000,000**.
- Favored hand = **TWO_PAIR**, multiplier = **100**. In `_settle`, if you win the pot **and** your hand is a two pair, your share is multiplied ×100 — a single favored win jumps you ~100k chips.
- `oneshot` catch: the first favored win sets `self.oneshot = True`; from then on **any hand with `payout == 0` zeroes your stack**. So after the first big multiplier hit you must keep winning every hand. Knowing the deck, that's just arithmetic.

---

## 4. The solver (`sol.py`)

`sol.py` re-imports the *real* server modules (`table`, `cards`, `seeder`) and hard-codes the leaked `d` as the config seed:

```python
CONFIG = ChallengeConfig(
    seed=104809956...031553,          # the leaked d for this instance
    favored_hand=getattr(HandRank, "TWO_PAIR"),
    multiplier=100,
)
t = PokerTable(CONFIG)

for i in range(20):                   # 20 hands
    best_c = best_p = 0
    for j in range(52):               # try every cut
        t2 = deepcopy(t)
        res = t2.play_hand(j)
        if res["payout"] > best_p:
            best_p, best_c = res["payout"], j
    t.play_hand(best_c)               # commit the best cut, advance RNG
    print(best_c)
```

The **two loops** are: outer = the 20 hands to play, inner = the 52 possible cut indices. For each hand it `deepcopy`s the table, simulates all 52 cuts, keeps the `cut_index` that maximizes `payout`, plays it for real (so the local RNG state advances exactly like the server will), and prints that cut. The result is a list of 20 cut indices that drive the stack past 1,000,000.

Because the local `PokerTable(seed=d)` is bit-identical to the live one (same code, same seed), those 20 cuts are guaranteed to reproduce the same winning hands on the server.

---

## 5. Full exploit chain

Order matters — crypto must write `d` *before* poker consumes it, and your poker session must be the one that grabs it.

1. **Connect to the crypto service** and read `d` from the `debug:` line (this connection also writes `d` into `/tmp/poker_seed.bin`):
   ```
   ncat --ssl <id>-chall.finals-inst.securinets.tn 443
   ```
   Grab the integer after `debug:`. (Or recover it from `n` + `p+67·q²` via the cubic if the debug line is ever removed.)

2. **Compute the 20 cuts offline** by putting that `d` into `sol.py` as `CONFIG.seed` and running it. It prints 20 cut indices.

3. **Connect to the poker service** — this consumes `seed = d` for the session:
   ```
   ncat --ssl <id>-poker.finals-inst.securinets.tn 443
   ```

4. **Send `play <cut>` for each of the 20 indices** in order. The stack climbs past the 1,000,000 target and the server prints the flag.

```
poker> play <c0>
poker> play <c1>
...
poker> play <c19>      ->  FLAG: Securinets{...}
```

### Timing notes
- `socat -T 90` gives a 90-second idle timeout per connection, so pre-compute the cuts in step 2 *before* opening the poker socket and fire the 20 plays back-to-back.
- Each fresh crypto connection generates a new `d`; the matching poker session must be the next consumer of the seed file, otherwise a stray poker connection (or a repeat) falls through to `os.urandom` and you lose the predictability. For a single solver this is naturally serialized.

---

## 6. Root causes / lessons

- **Secret reuse across trust boundaries:** an RSA private exponent `d` doubles as a PRNG seed shared between two services through a world-readable `/tmp` file. One service's secret becomes the other's entropy.
- **`random.Random` is not a CSPRNG:** seeding a game RNG with any recoverable value makes every "shuffle" deterministic and replayable.
- **Debug leftovers kill:** `print(f"debug: {self.core.d}") #TODO: remove` hands out the private key, collapsing the intended cubic-factoring step into a single `read()`.
- **Fixing it** would mean: never derive the game seed from the crypto key (use independent `os.urandom`), don't share seed state through `/tmp`, remove the debug print, and not leak `p + 67·q²` alongside `n`.
