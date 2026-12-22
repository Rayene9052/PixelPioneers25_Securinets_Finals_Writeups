from cards import HandRank
from render import Renderer
from table import ChallengeConfig, PokerTable
from seeder import get_seed
from copy import deepcopy

CONFIG = ChallengeConfig(
    seed=104809956396854154699468484176114474682674583904902674809237310166045540367656392990820199339936495944181881962290187884570829980221905103458854468322694970933516599626856707066574696406209122164511129314206264306555809142331440199678031825241080128561987075113985592230171651167328232218453292712537335031553,
    favored_hand=getattr(HandRank, "TWO_PAIR"),
    multiplier=100
)

t = PokerTable(CONFIG)

for i in range(20):
    best_c=best_p=0
    for j in range(52):
        t2=deepcopy(t)
        res=t2.play_hand(j)
        payout=res["payout"]
        if payout>best_p:
            best_p=payout
            best_c=j
    t.play_hand(best_c)
    print(best_c)