local t = {}
rawset(t, "x", 42)
print(t.x)
--> =42

print(pcall(rawset, t, nil, 12), pcall(rawset, t, "y"), pcall(rawset, "a", "x", 42), 0)
--> =false	false	false	0

-- A loop can change the values of a table with rawset, and sees each key once.
do
    local t, n = {a=1, b=2, c=3, d=4}, 0
    for k, v in pairs(t) do
        rawset(t, k, v * 10)
        n = n + 1
    end
    print(n, t.a, t.b, t.c, t.d)
    --> =4	10	20	30	40
end
