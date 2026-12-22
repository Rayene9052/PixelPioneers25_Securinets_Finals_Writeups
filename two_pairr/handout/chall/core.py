from Crypto.Util.number import getPrime, GCD

class ChallengeCore:
    def __init__(self):
        self.e = 0x10001
        self.gen_params()

    def gen_params(self):
        while True:
            self.p = getPrime(512)
            self.q = getPrime(512)
            self.phi = (self.p - 1) * (self.q - 1)
            if GCD(self.e, self.phi) == 1:
                break
        self.n = self.p * self.q
        self.d = pow(self.e, -1, self.phi)

    def leak(self):
        return self.p+67*self.q**2

    def encrypt(self, m):
        return pow(m, self.e, self.n)