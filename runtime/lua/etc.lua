do
    local function f(...)
        print(...)
    end
    f(1, 2)
    --> =1	2

    local function f(...)
        local a, b, c = ..., ...
        print(a, b, c)
    end
    f(1, 2, 3)
    --> =1	1	2

    f(1)
    --> =1	1	nil

    f()
    --> =nil	nil	nil
end

do
    local function c(t)
        print(table.concat(t, '-'))
    end

    local function f(...)
        c({...})
        c({"a", "b", ...})
    end
    f(1, 2)
    --> =1-2
    --> =a-b-1-2

    local function g()
        return 3, 2, 1
    end
    c({g()})
    --> =3-2-1

    c({1, 2, g()})
    --> =1-2-3-2-1

    c({g(), g()})
    --> =3-3-2-1
end

do
    local function f()
        return 1, 2
    end

    print(f())
    --> =1	2

    print((f()))
    --> =1

    local a, b = (f())
    print(b)
    --> =nil

    local t = {f()}
    print(#t)
    --> =2

    t = {(f())}
    print(#t)
    --> =1
end

-- In brackets, "..." is one value.
do
    local function count(...) return select("#", ...) end

    local function ret(...) return (...) end
    print(ret(1, 2, 3))
    --> =1
    print(count(ret(1, 2, 3)), count(ret()))
    --> =1	1

    local function rets(...) return 0, ((...)) end
    print(rets(1, 2, 3))
    --> =0	1

    local function arg(...) return count((...)), count(0, (...)) end
    print(arg(1, 2, 3))
    --> =1	2

    local function tbl(...) return #{(...)}, #{0, (...)}, #{(...), ...} end
    print(tbl(1, 2, 3))
    --> =1	2	4

    local function assign(...)
        local a, b = (...)
        local c, d
        c, d = (...)
        return a, b, c, d
    end
    print(assign(1, 2, 3))
    --> =1	nil	1	nil

    local function other(...)
        for x in (...) do return x end
    end
    print(other(function() return "called" end))
    --> =called
    print((function(...) if (...) then return (...).x, (...)["y"] end end)({x = 1, y = 2}))
    --> =1	2
end

-- "..." is that of the innermost function: it cannot be used if that function
-- doesn't have it as a parameter, even if one around it does.
do
    local function try(src)
        local f, err = load(src, "=src")
        print(f and "ok" or err)
    end

    try("function f() return ... end")
    --> =src:1:21: cannot use '...' outside a vararg function near '...'
    try("function f(...) return function(x) return x, (...) end end")
    --> =src:1:47: cannot use '...' outside a vararg function near '...'
    try("function f() local g = function(...) end g(...) end")
    --> =src:1:44: cannot use '...' outside a vararg function near '...'
    try("function o:m() if false then return {...} end end")
    --> =src:1:38: cannot use '...' outside a vararg function near '...'

    try("local f = function() end return ...")
    --> =ok
    try("function f() return function(...) return ... end end")
    --> =ok
    try("function f(...) local g = function() end return ... end")
    --> =ok
    try("function f(...t) return t, ... end")
    --> =ok
end
