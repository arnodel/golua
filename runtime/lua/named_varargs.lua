-- Test named vararg tables (Lua 5.5 feature)

local function test(src)
    local res, err = load(src)
    if res ~= nil then
        print(pcall(res))
    else
        print(false, err)
    end
end

-- Test 1: Named vararg basic access
do
  local function f(...args)
    print(args[1], args[2], args[3])
  end
  f(10, 20, 30)
end
--> =10	20	30

-- Test 2: Named vararg with regular parameters
do
  local function f(a, b, ...rest)
    print(a, b, rest[1], rest[2])
  end
  f(1, 2, 3, 4, 5)
end
--> =1	2	3	4

-- Test 3: Named vararg is read-only
test[[
  local function f(...args)
    args = {}
  end
  f(1)
]]
--> ~false\t.*attempt to reassign constant variable 'args'

-- Test 4: Both ... and name work
do
  local function f(...args)
    print(...)
    print(args[1], args[2])
  end
  f(10, 20, 30)
end
--> =10	20	30
--> =10	20

-- Test 5: Backward compatibility - vararg without name
do
  local function f(...)
    local t = {...}
    print(t[1], t[2])
  end
  f(100, 200)
end
--> =100	200

-- Test 6: Empty varargs
do
  local function f(...args)
    print(args[1])
  end
  f()
end
--> =nil

-- Test 7: Vararg in nested function
do
  local function outer(...x)
    local function inner()
      return x[1], x[2]
    end
    print(inner())
  end
  outer(5, 10, 15)
end
--> =5	10

-- Test 8: Named vararg with select
do
  local function f(...args)
    print(select('#', ...))
    print(args[2])
  end
  f(1, 2, 3)
end
--> =3
--> =2

-- Test 9: Can modify table elements (table is mutable, var is const)
do
  local function f(...args)
    args[1] = 999
    print(args[1], args[2])
  end
  f(10, 20)
end
--> =999	20

-- Test 10: Named vararg with iteration
do
  local function sum(...nums)
    local total = 0
    for i = 1, select('#', ...) do
      total = total + nums[i]
    end
    print(total)
  end
  sum(1, 2, 3, 4, 5)
end
--> =15

-- Test 11: Shared mutation - modify args affects ...
do
  local function f(...args)
    print(...)
    args[1] = 999
    print(...)
  end
  f(10, 20, 30)
end
--> =10	20	30
--> =999	20	30

-- Test 12: Shared mutation - setting nil
do
  local function f(...args)
    print(...)
    args[2] = nil
    print(...)
  end
  f(10, 20, 30)
end
--> =10	20	30
--> =10	nil	30

-- Test 13: Upvalue capture - args captured in inner function
do
  local function outer(...args)
    args[1] = 999
    local function inner()
      return args[1], args[2]
    end
    print(inner())
    args[1] = 111
    print(inner())
  end
  outer(10, 20, 30)
end
--> =999	20
--> =111	20

-- Test 14: Upvalue capture - return captured args
do
  local function outer(...args)
    local function inner()
      return args
    end
    return inner
  end
  local captured = outer(10, 20, 30)
  local t = captured()
  print(t[1], t[2], t[3])
  t[1] = 999
  print(t[1], t[2], t[3])
end
--> =10	20	30
--> =999	20	30

-- Test 15: Upvalue capture - modify and return args
do
  local function outer(...args)
    args[1] = 888
    return args
  end
  local t = outer(10, 20, 30)
  print(t[1], t[2], t[3])
  t[1] = 777
  print(t[1], t[2], t[3])
end
--> =888	20	30
--> =777	20	30

-- Test 16: Upvalue capture - multiple references to same args
do
  local function outer(...args)
    local ref1 = args
    local ref2 = args
    print(ref1[1], ref2[1])
    ref1[1] = 111
    print(ref1[1], ref2[1])
    ref2[1] = 222
    print(ref1[1], ref2[1])
  end
  outer(10, 20, 30)
end
--> =10	10
--> =111	111
--> =222	222

-- Test 17: Modifying t.n shrinks ... expansion
do
  local function f(...t)
    print(select('#', ...))
    t.n = 2
    print(select('#', ...))
    print(...)
  end
  f(10, 20, 30, 40)
end
--> =4
--> =2
--> =10	20

-- Test 18: Modifying t.n grows ... expansion
do
  local function f(...t)
    t[4] = 40
    t[5] = 50
    t.n = 5
    print(select('#', ...))
    print(...)
  end
  f(10, 20, 30)
end
--> =5
--> =10	20	30	40	50

-- Test 19: t.n = 0 gives empty ...
do
  local function f(...t)
    t.n = 0
    print(select('#', ...))
  end
  f(10, 20, 30)
end
--> =0

-- Test 20: {...} creates a new table using t.n
do
  local function f(...t)
    t.n = 2
    local copy = {...}
    print(#copy, copy[1], copy[2], copy[3])
  end
  f(10, 20, 30)
end
--> =2	10	20	nil

-- Test 21: Invalid t.n values give errors
do
  local function aux(n, ...t)
    t.n = n
    return ...
  end
  print(pcall(aux, -1, 1, 2))
  print(pcall(aux, "hello", 1, 2))
  print(pcall(aux, 1.5, 1, 2))
  print(pcall(aux, nil, 1, 2))
  print(pcall(aux, false, 1, 2))
  print(pcall(aux, 1.0, 1, 2))
end
--> ~false.*no proper 'n'
--> ~false.*no proper 'n'
--> ~false.*no proper 'n'
--> ~false.*no proper 'n'
--> ~false.*no proper 'n'
--> ~false.*no proper 'n'

-- Test 22: Modifying elements beyond original range
do
  local function f(a, ...t)
    for k, v in pairs(a) do t[k] = v end
    return ...
  end
  local a, b, c, d, e = f({11, [5] = 24}, 1, 2, 3, nil, 4)
  print(a, b, c, d, e)
end
--> =11	2	3	nil	24

-- Test 23: Growing n beyond original size with hash-only elements
do
  local function f(...t)
    t.n = 30
    t[20] = "a"
    t[30] = "b"
    print(select('#', ...))
    print(select(20, ...))
    print(select(30, ...))
  end
  f(1)
end
--> =30
--> =a	nil	nil	nil	nil	nil	nil	nil	nil	nil	b
--> =b

-- Test 24: Passing modified varargs to another function
do
  local function g(...)
    print(select('#', ...), ...)
  end
  local function f(...t)
    t.n = 2
    g(...)
  end
  f(10, 20, 30, 40)
end
--> =2	10	20

-- A method can name its varargs too.
do
    local o = {name = "o"}

    function o:all(...t) return self.name, t.n, t[1], t[2] end
    print(o:all(7, 8))
    --> =o	2	7	8

    function o:rest(x, ...t) return self.name, x, t.n, t[1], ... end
    print(o:rest(7, 8, 9))
    --> =o	7	2	8	8	9

    o.p = {name = "p"}
    function o.p:none(...t) return self.name, t.n end
    print(o.p:none())
    --> =p	0

    -- The name is a constant, as in other functions.
    print(load("function o:m(...t) t = 1 end", "=src"))
    --> ~^nil\t.*attempt to reassign constant variable 't'
end

-- Nils at the end don't count in the length, and t.n is the number of values.
do
    local function f(...t)
        local len = #t
        t[#t + 1] = "x"
        return len, t.n, t[1], t[2], t[3]
    end
    print(f(1, nil))
    --> =1	2	1	x	nil
    print(f(1, 2, nil, nil))
    --> =2	4	1	2	x
    print(f(nil, nil))
    --> =0	2	x	nil	nil
end
