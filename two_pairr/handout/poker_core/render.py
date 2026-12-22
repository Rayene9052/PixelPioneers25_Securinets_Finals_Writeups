import re

ANSI = re.compile(r"\x1b\[[0-9;]*m")
SUITS = {"c": "♣", "d": "♦", "h": "♥", "s": "♠"}
SEAT_W = 15
FELT_W = 38
GAP = 3


def vlen(text):
    return len(ANSI.sub("", text))


def pad(text, width):
    return text + " " * (width - vlen(text))


def center(text, width):
    left = (width - vlen(text)) // 2
    return " " * left + pad(text, width - left)


def hjoin(blocks, gap=GAP):
    widths = [max(vlen(line) for line in b) for b in blocks]
    height = max(len(b) for b in blocks)
    return [
        (" " * gap).join(pad(b[i] if i < len(b) else "", w) for b, w in zip(blocks, widths))
        for i in range(height)
    ]


class Renderer:
    def __init__(self):
        pass

    def paint(self, text, *codes):
        if not codes:
            return text
        return f"\x1b[{';'.join(codes)}m{text}\x1b[0m"

    def face_up(self, card):
        rank = "10" if card[0] == "T" else card[0]
        suit = card[1]
        ink = ("31", "1") if suit in "dh" else ("1",)
        body = [f"{rank:<4}", f"{SUITS[suit]:^4}", f"{rank:>4}"]
        return ["┌────┐", *(f"│{self.paint(b, *ink)}│" for b in body), "└────┘"]

    def face_down(self):
        back = self.paint("░░░░", "34")
        return ["┌────┐", *[f"│{back}│"] * 3, "└────┘"]

    def empty(self):
        return [self.paint(s, "2") for s in ("╭╌╌╌╌╮", "╎    ╎", "╎    ╎", "╎    ╎", "╰╌╌╌╌╯")]

    def felt(self, board, pot):
        edge = lambda s: self.paint(s, "32")
        inner = FELT_W - 2
        pot_line = self.paint(f"POT {pot:,}", "1", "33") if pot else ""
        cards = hjoin(board or [self.empty() for _ in range(5)], gap=1)
        return [
            edge("╭" + "─" * inner + "╮"),
            *(edge("│") + center(line, inner) + edge("│") for line in [pot_line, *cards]),
            edge("╰" + "─" * inner + "╯"),
        ]

    def seat(self, table, result, i, played):
        n = table.NUM_PLAYERS
        button = (table.button_pos - 1) % n if played else table.button_pos
        tag = {0: "D", 1: "SB", 2: "BB"}.get((i - button) % n, "")
        is_player = i == table.PLAYER_SEAT
        winner = i in result.get("winners", ())

        if winner:
            style = ("1", "33")
        else:
            style = ("1", "36") if is_player else ("1",)
        label = self.paint("You" if is_player else f"Bot {i}", *style)
        if tag:
            label += " " + self.paint(f"[{tag}]", "35")

        if played:
            cards = [self.face_up(c) for c in result["hole_cards"][i]]
            hand = result["seat_hands"][i].replace("_", " ").lower()
            status = self.paint(hand, *(("1", "32") if winner else ("2",)))
        else:
            cards = [self.face_down(), self.face_down()]
            status = ""

        return [
            center(label, SEAT_W),
            center(self.paint(f"{table.chips[i]:,}", "33"), SEAT_W),
            *(center(row, SEAT_W) for row in hjoin(cards, gap=1)),
            center(status, SEAT_W),
        ]

    def header(self, table, result, played):
        cfg = table.cfg
        hand_number = result["hand_number"] if played else table.hand_number
        details = (
            f"   blinds {cfg.small_blind}/{cfg.big_blind}"
            f"   goal {cfg.target_chips:,}"
            f"   favored {cfg.favored_hand.name}"
        )
        return self.paint(f"Hand #{hand_number}", "1") + self.paint(details, "2")

    def outcome(self, table, result):
        hand = result["player_hand"]
        if table.PLAYER_SEAT in result["winners"]:
            line = self.paint(f"You win with {hand}", "1", "32")
            if result["payout"]:
                line += f" and collect {result['payout']:,}"
        else:
            line = self.paint(f"You lose with {hand}", "1", "31")
        if result["favored_triggered"]:
            line += self.paint("  (favored hand multiplier!)", "35")
        return line

    def footer(self, table, result, played):
        lines = []
        if result.get("action") == "sit_out":
            lines.append(f"Sat out {result['skipped_hands']} hand(s), paid {result['blinds_paid']} in blinds.")
        if played:
            lines.append(self.outcome(table, result))
        if "flag" in result:
            lines.append(self.paint("FLAG: " + result["flag"], "1", "32"))
        if table.busted:
            lines.append(self.paint("You are out of chips.", "1", "31"))
        if table.won:
            lines.append(self.paint("Target reached.", "1", "32"))
        return lines

    def __call__(self, table, result):
        if "error" in result:
            return self.paint("error: " + result["error"], "31")

        played = "board" in result
        seats = [self.seat(table, result, i, played) for i in range(table.NUM_PLAYERS)]
        board = [self.face_up(c) for c in result["board"]] if played else None
        bottom, left, top, right = seats
        middle = hjoin([left, self.felt(board, result.get("pot", 0)), right])
        width = max(vlen(row) for row in middle)

        return "\n".join([
            self.header(table, result, played),
            "",
            *(center(row, width) for row in top),
            *middle,
            *(center(row, width) for row in bottom),
            "",
            *self.footer(table, result, played),
        ])
