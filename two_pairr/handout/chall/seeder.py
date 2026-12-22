import tempfile
import os

temp_dir = tempfile.gettempdir()

SEED_FILE = os.path.join(temp_dir, "poker_seed.bin")
USED_FILE = os.path.join(temp_dir, "poker_seed.used")

def read_int(path):
    try:
        with open(path, "r") as f:
            return int(f.read().strip() or "0")
    except (FileNotFoundError, ValueError):
        return 0

def atomic_write_int(path, value):
    tmp = path + ".tmp"
    with open(tmp, "w") as f:
        f.write(str(value))
        f.flush()
        os.fsync(f.fileno())
    os.replace(tmp, path)

def write_seed(seed):
    if seed is None:
        raise ValueError("seed cannot be None")
    elif seed == 0:
        raise ValueError("seed cannot be 0")
    match seed:
        case int():
            atomic_write_int(SEED_FILE, seed)
        case bytes():
            atomic_write_int(SEED_FILE, int.from_bytes(seed, "big"))
        case _:
            raise TypeError(f"Unsupported seed type: {type(seed)}")

def get_seed():
    current_seed = read_int(SEED_FILE)
    last_used    = read_int(USED_FILE)

    if current_seed == 0 or current_seed == last_used:
        seed = int.from_bytes(os.urandom(32), "big")
        atomic_write_int(SEED_FILE, seed)
        atomic_write_int(USED_FILE, seed)
    else:
        seed = current_seed
        atomic_write_int(USED_FILE, seed)

    return seed

