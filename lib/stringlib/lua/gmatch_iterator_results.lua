local function report(label, f)
    local r = table.pack(f())
    local parts = {label, "n=" .. tostring(r.n)}
    for i = 1, r.n do
        parts[#parts + 1] = string.format("[%d]=%s", i, tostring(r[i]))
    end
    print(table.concat(parts, " "))
end

report("no-match-first", function() return string.gmatch("abc", "x")() end)
--> =no-match-first n=0

local f = string.gmatch("abc", "x")
report("no-match-call1", f)
--> =no-match-call1 n=0
report("no-match-call2", f)
--> =no-match-call2 n=0

local g = string.gmatch("abc", "b")
report("match-call1", g)
--> =match-call1 n=1 [1]=b
report("match-exhausted", g)
--> =match-exhausted n=0
report("match-exhausted-again", g)
--> =match-exhausted-again n=0

report("init-lenplus1", function() return string.gmatch("abc", "", 4)() end)
--> =init-lenplus1 n=1 [1]=
report("init-lenplus2", function() return string.gmatch("abc", "", 5)() end)
--> =init-lenplus2 n=0
