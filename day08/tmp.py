# pre calculate the largest seed length we will need
n=0
length=8
while length<100000000000000: # 100 trillion lol
    n+=1
    length+=n
print(n)
print(length)
