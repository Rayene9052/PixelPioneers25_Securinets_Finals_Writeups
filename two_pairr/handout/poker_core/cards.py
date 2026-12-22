from collections import Counter
from enum import IntEnum
from itertools import combinations

RANKS = "23456789TJQKA"
SUITS = "cdhs"
WHEEL = [14, 5, 4, 3, 2]


class HandRank(IntEnum):
    HIGH_CARD = 0
    ONE_PAIR = 1
    TWO_PAIR = 2
    THREE_OF_A_KIND = 3
    STRAIGHT = 4
    FLUSH = 5
    FULL_HOUSE = 6
    FOUR_OF_A_KIND = 7
    STRAIGHT_FLUSH = 8
    ROYAL_FLUSH = 9


def card_str(card):
    return RANKS[card % 13] + SUITS[card // 13]


def shuffled_deck(rng):
    deck = list(range(52))
    for i in range(51, 0, -1):
        j = rng.randint(0, i)
        deck[i], deck[j] = deck[j], deck[i]
    return deck


def _straight_high(unique_ranks):
    if len(unique_ranks) != 5:
        return 0
    if unique_ranks[0] - unique_ranks[4] == 4:
        return unique_ranks[0]
    if unique_ranks == WHEEL:
        return 5
    return 0


def _eval_5cards(cards):
    ranks = sorted((c % 13 + 2 for c in cards), reverse=True)
    is_flush = len({c // 13 for c in cards}) == 1
    straight_high = _straight_high(sorted(set(ranks), reverse=True))

    if straight_high and is_flush:
        if straight_high == 14:
            return (HandRank.ROYAL_FLUSH, 14)
        return (HandRank.STRAIGHT_FLUSH, straight_high)

    counts = sorted(Counter(ranks).items(), key=lambda x: (x[1], x[0]), reverse=True)
    pattern = tuple(c for _, c in counts)
    ordered_ranks = tuple(r for r, _ in counts)

    if pattern == (4, 1):
        return (HandRank.FOUR_OF_A_KIND, *ordered_ranks)
    if pattern == (3, 2):
        return (HandRank.FULL_HOUSE, *ordered_ranks)
    if is_flush:
        return (HandRank.FLUSH, *ranks)
    if straight_high:
        return (HandRank.STRAIGHT, straight_high)
    if pattern == (3, 1, 1):
        return (HandRank.THREE_OF_A_KIND, *ordered_ranks)
    if pattern == (2, 2, 1):
        return (HandRank.TWO_PAIR, *ordered_ranks)
    if pattern == (2, 1, 1, 1):
        return (HandRank.ONE_PAIR, *ordered_ranks)
    return (HandRank.HIGH_CARD, *ranks)


def evaluate_7cards(cards):
    return max(_eval_5cards(combo) for combo in combinations(cards, 5))
