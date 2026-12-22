import json
import os
from cards import HandRank
from render import Renderer
from table import ChallengeConfig, PokerTable
from seeder import get_seed

FLAG = os.getenv("FLAG", "Securinets{testing_lol}")
MULT = int(os.getenv("POKER_MULTIPLIER", "100"))
FAV_HAND = os.getenv("POKER_FAVORED_HAND", "TWO_PAIR")


CONFIG = ChallengeConfig(
    seed=get_seed(),
    favored_hand=getattr(HandRank, FAV_HAND),
    multiplier=MULT,
    flag=FLAG,
)

HELP = """\
commands:
  play <cut 0-51> [extra_bet]   play one hand
  sit [count]                   skip hands (default 1), blinds still apply
  status                        show the table
  help                          this text
  quit                          leave

example: play 24 100"""

USAGE = {
    "play": "play <cut 0-51> [extra_bet]",
    "sit": "sit [count]",
}


def parse_ints(args):
    try:
        return [int(a, 0) for a in args]
    except ValueError:
        return None


def run_command(table, line):
    tokens = line.split()
    if not tokens:
        return None

    cmd = tokens[0].lower()
    args = parse_ints(tokens[1:])
    if args is None:
        usage = USAGE.get(cmd, f"{cmd} takes no arguments")
        return {"error": f"arguments must be integers. usage: {usage}"}

    if cmd == "play":
        if not 1 <= len(args) <= 2:
            return {"error": f"usage: {USAGE[cmd]}"}
        return table.play_hand(*args)
    if cmd == "sit":
        if len(args) > 1:
            return {"error": f"usage: {USAGE[cmd]}"}
        return table.sit_out(*args)
    if cmd == "status":
        return table.status()
    return {"error": f"unknown command '{cmd}'. Type help."}


def loop(table, render):
    print(render(table, table.status()))
    prompt = "poker> "
    while True:
        try:
            line = input(prompt)
        except EOFError:
            return

        word = line.strip().lower()
        if word in ("quit", "exit"):
            return
        if word == "help":
            print(HELP)
            continue

        result = run_command(table, line)
        if result is None:
            continue
        print(render(table, result))
        print(f"Raw JSON: {json.dumps(result)}")


def main():
    loop(PokerTable(CONFIG), Renderer())


if __name__ == "__main__":
    main()
