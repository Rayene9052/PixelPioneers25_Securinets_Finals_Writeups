import random
from dataclasses import dataclass

from cards import HandRank, card_str, evaluate_7cards, shuffled_deck

GAME_OVER = "Game over."


@dataclass(frozen=True)
class ChallengeConfig:
    seed: int
    favored_hand: HandRank
    multiplier: int
    target_chips: int = 1_000_000
    starting_chips: int = 1_000
    small_blind: int = 10
    big_blind: int = 20
    bot_buyin: int = 2_000
    max_bet_per_hand: int = 250
    flag: str = "Securinets{testing_lol}"


class PokerTable:
    NUM_PLAYERS = 4
    PLAYER_SEAT = 0
    BOT_SEATS = range(1, NUM_PLAYERS)

    def __init__(self, config):
        self.cfg = config
        self.rng = random.Random(config.seed)
        self.hand_number = 0
        self.button_pos = 0
        self.chips = [config.starting_chips] + [config.bot_buyin] * len(self.BOT_SEATS)
        self.busted = False
        self.won = False
        self.oneshot = False

    def status(self):
        return {
            "action": "status",
            "hand_number": self.hand_number,
            "button_pos": self.button_pos,
            "chips": list(self.chips),
            "player_chips": self.chips[self.PLAYER_SEAT],
            "busted": self.busted,
            "won": self.won,
        }

    @property
    def _finished(self):
        return self.busted or self.won

    @property
    def _player_blind(self):
        offset = (self.PLAYER_SEAT - self.button_pos) % self.NUM_PLAYERS
        return {1: self.cfg.small_blind, 2: self.cfg.big_blind}.get(offset, 0)

    def _advance_hand(self):
        self.hand_number += 1
        self.button_pos = (self.button_pos + 1) % self.NUM_PLAYERS

    def _top_up_bots(self):
        min_needed = self.cfg.big_blind + self.cfg.max_bet_per_hand
        for seat in self.BOT_SEATS:
            if self.chips[seat] < min_needed:
                self.chips[seat] = self.cfg.bot_buyin

    def _charge_player_blind(self):
        paid = min(self.chips[self.PLAYER_SEAT], self._player_blind)
        self.chips[self.PLAYER_SEAT] -= paid
        self.busted = self.chips[self.PLAYER_SEAT] <= 0
        return paid

    def _deal(self, cut_index):
        raw_deck = shuffled_deck(self.rng)
        deck = raw_deck[cut_index:] + raw_deck[:cut_index]

        hole = [[] for _ in range(self.NUM_PLAYERS)]
        for i in range(2 * self.NUM_PLAYERS):
            hole[(self.button_pos + 1 + i) % self.NUM_PLAYERS].append(deck[i])

        rest = deck[2 * self.NUM_PLAYERS:]
        return hole, rest[1:4] + [rest[5], rest[7]]

    def _collect_bets(self, extra_bet):
        cfg = self.cfg
        extra = cfg.max_bet_per_hand if extra_bet is None else max(0, min(extra_bet, cfg.max_bet_per_hand))
        player_commit = min(self.chips[self.PLAYER_SEAT], cfg.big_blind + extra)

        contributions = [
            player_commit if seat == self.PLAYER_SEAT else min(self.chips[seat], max(cfg.big_blind, player_commit))
            for seat in range(self.NUM_PLAYERS)
        ]
        for seat, amount in enumerate(contributions):
            self.chips[seat] -= amount
        return sum(contributions)

    def _is_favored(self, rank):
        return rank == self.cfg.favored_hand

    def _settle(self, winners, pot, player_rank):
        share = pot // len(winners)
        for seat in winners:
            if seat != self.PLAYER_SEAT:
                self.chips[seat] += share
        if self.PLAYER_SEAT not in winners:
            return False, 0

        favored = self._is_favored(player_rank)
        chips = self.chips[self.PLAYER_SEAT]
        if favored:
            share *= self.cfg.multiplier
        self.chips[self.PLAYER_SEAT] = chips + share
        return favored, share

    def sit_out(self, count=1):
        if self._finished:
            return {"error": GAME_OVER}
        if not isinstance(count, int) or count < 1:
            return {"error": "count must be a positive integer."}

        skipped = 0
        blinds_paid = 0
        for _ in range(count):
            shuffled_deck(self.rng)
            blinds_paid += self._charge_player_blind()
            self._advance_hand()
            skipped += 1
            if self.busted:
                break

        return {
            "action": "sit_out",
            "skipped_hands": skipped,
            "blinds_paid": blinds_paid,
            "hand_number": self.hand_number,
            "button_pos": self.button_pos,
            "player_chips": self.chips[self.PLAYER_SEAT],
            "busted": self.busted,
        }

    def play_hand(self, cut_index, extra_bet=None):
        if self._finished:
            return {"error": GAME_OVER}
        if not 0 <= cut_index < 52:
            return {"error": "cut_index must be in range 0..51."}

        self._top_up_bots()
        hole, board = self._deal(cut_index)
        pot = self._collect_bets(extra_bet)

        scores = [evaluate_7cards(cards + board) for cards in hole]
        winners = [seat for seat, score in enumerate(scores) if score == max(scores)]
        player_rank = HandRank(scores[self.PLAYER_SEAT][0])
        favored, payout = self._settle(winners, pot, player_rank)

        if self.oneshot:
            if payout == 0:
                self.chips[self.PLAYER_SEAT] = 0
        else:
            if favored:
                self.oneshot = True


        hand_number = self.hand_number
        self._advance_hand()

        player_chips = self.chips[self.PLAYER_SEAT]
        self.busted = player_chips <= 0
        self.won = player_chips >= self.cfg.target_chips

        result = {
            "hand_number": hand_number,
            "cut_index": cut_index,
            "player_hole": [card_str(c) for c in hole[self.PLAYER_SEAT]],
            "hole_cards": [[card_str(c) for c in cards] for cards in hole],
            "seat_hands": [HandRank(score[0]).name for score in scores],
            "board": [card_str(c) for c in board],
            "player_hand": player_rank.name,
            "winners": winners,
            "pot": pot,
            "favored_triggered": favored,
            "payout": payout,
            "player_chips": player_chips,
            "busted": self.busted,
            "won": self.won,
        }
        if self.won:
            result["flag"] = self.cfg.flag
        return result
