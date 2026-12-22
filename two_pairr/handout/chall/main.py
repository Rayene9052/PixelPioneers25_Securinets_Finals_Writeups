from core import ChallengeCore
from seeder import write_seed

class Challenge:
    def __init__(self):
        self.core = ChallengeCore()
        self.seed = self.core.d
        write_seed(self.seed)

    def sign(self, msg):
        return self.core.sign(msg)

    def run(self):
        print(f"Public Key: {self.core.n}, {self.core.e}")
        enc = self.core.encrypt(self.seed)
        print(f"CT: {enc}")
        print(f"Some food for thought: {self.core.leak()}")
        print(f"debug: {self.core.d}") #TODO: remove


if __name__ == "__main__":
    chall = Challenge()
    chall.run()