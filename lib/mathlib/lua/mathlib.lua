local function checknumarg(f)
    local ok = not pcall(f) and not pcall(f, {})
    if ok then
        print "ok"
    else
        print "bad"
    end
end

local inf = 1/0
local ninf = -1/0
local nan = 0/0

print(-inf == ninf)
--> =true

do
    checknumarg(math.abs)
    --> =ok

    print(math.abs(12))
    --> =12

    print(math.abs(-12))
    --> =12

    print(math.abs(-0.5))
    --> =0.5

    print(math.abs("-123"))
    --> =123

    print(pcall(math.abs))
    --> ~false\t.*value needed

    print(pcall(math.abs, {}))
    --> ~false\t.*must be a number
end

do
    checknumarg(math.ceil)
    --> =ok

    print(math.ceil(123))
    --> =123

    print(math.ceil(12.7))
    --> =13

    print(math.ceil(-8.2))
    --> =-8

    print(math.ceil("888.5673"))
    --> =889

    print(math.type(math.floor(3.5)))
    --> =integer
end

do
    checknumarg(math.exp)
    --> =ok

    print(math.exp(0))
    --> =1.0
    
end

do
    checknumarg(math.floor)
    --> =ok

    print(math.floor(123))
    --> =123

    print(math.floor(12.7))
    --> =12

    print(math.floor(-8.2))
    --> =-9

    print(math.floor("888.5673"))
    --> =888

    print(math.type(math.floor(3.5)))
    --> =integer
end

do
    checknumarg(math.log)
    --> =ok

    print(math.log(1))
    --> =0.0

    print(math.log(8, 2))
    --> =3.0

    print(pcall(math.log, 3, {}))
    --> ~false\t.*#2 must be a number
end

do
    print(pcall(math.min))
    --> ~false

    print(pcall(math.max))
    --> ~false

    print(math.max(3, 5, 2, 1))
    --> =5

    print(math.min(3, 5, 2, 1))
    --> =1

    print(pcall(math.min, 1, true))
    --> ~false

    print(pcall(math.max, 1, "true"))
    --> ~false

end

do
    checknumarg(math.modf)
    --> =ok

    print(math.modf(23))
    --> =23	0.0

    print(math.modf(1.5))
    --> =1.0	0.5

    print(math.modf(-1.5))
    --> =-1.0	-0.5

    print(math.modf(1/0))
    --> =inf	0.0

    print(math.modf(-1/0))
    --> =-inf	0.0

end

do
    checknumarg(math.rad)
    --> =ok

    checknumarg(math.deg)
    --> =ok

    print(math.rad(90) == math.pi / 2)
    --> =true

    print(math.deg(math.pi) == 180)
    --> =true
end

do
    math.randomseed()
    local r1 = math.random()
    math.randomseed()
    local r2 = math.random()
    print(r1 == r2)
    --> =false

    local s1, s2 = math.randomseed()
    r1 = math.random()
    math.randomseed(s1, s2)
    r2 = math.random()
    print(r1 == r2)
    --> =true

    print(not pcall(math.randomseed, "hi"))
    --> =true

    print(not pcall(math.randomseed, 1, {}))
    --> =true

    print(not pcall(math.randomseed, 1.1, 2))
    --> =true

    print(not pcall(rand))
    --> =true

    local r = math.random()
    print(r >= 0 and r <= 1)
    --> =true

    local rands = {}
    math.randomseed(5)
    for i = 1, 20 do
        rands[i] = math.random(i, 2*i)
    end

    math.randomseed(5)
    local out, diff = 0, 0
    for i = 1, 20 do
        r = math.random(i, 2*i)
        if r < i or r > 2*i then
            out = out + 1
        end
        if rands[i] ~= r then
            diff = diff + 1
        end
    end
    print(out, diff)
    --> =0	0

    print(math.random(5, 5))
    --> =5

    local t={}
    for i = 1, 100 do
        t[math.random(-2,-1)] = true
    end
    print(t[-2] and t[-1])
    --> =true

    print((pcall(math.random, 2, 1)))
    --> =false

    print(pcall(math.random, "x"))
    --> ~^false\t.*#1 must be an integer

    print(pcall(math.random, 1.5))
    --> ~^false\t.*#1 must be an integer

    print(math.random(0, math.maxinteger) >= 0)
    --> =true

    -- New in Lua 5.4
    print(math.random(0) == math.random(0))
    --> =false

    -- Any interval works
    print(math.random(-1, math.maxinteger) >= -1)
    --> =true
end

do
    checknumarg(math.sin)
    --> =ok

    checknumarg(math.cos)
    --> =ok

    checknumarg(math.tan)
    --> =ok

    local function toz(f)
        return function(x)
            local y = f(x)
            if math.abs(y) < 1e-15 then
                return 0
            elseif math.abs(y) > 1e15 then
                return 1/0
            end
            return y
        end
    end
    local pi = math.pi
    local sin = toz(math.sin)
    local cos = toz(math.cos)
    local tan = toz(math.tan)

    print(sin(0), sin(pi/2), sin(pi), sin(3*pi/2))
    --> =0	1.0	0	-1.0

    print(cos(0), cos(pi/2), cos(pi), cos(3*pi/2))
    --> =1.0	0	-1.0	0

    print(tan(0), tan(pi/2), tan(pi), tan(3*pi/2))
    --> =0	inf	0	inf
end

do
    checknumarg(math.asin)
    --> =ok

    checknumarg(math.acos)
    --> =ok

    checknumarg(math.atan)
    --> =ok

    local function round(num) 
        if num >= 0 then return math.floor(num+.5) 
        else return math.ceil(num-.5) end
    end

    local function top(f)
        return function(x)
            local y = 4*f(x)/math.pi
            local ry = round(y)
            if math.abs(y - ry) > 1e-15 then
                return ry
            end
            return y
        end
    end

    local acos = top(math.acos)
    local asin = top(math.asin)
    local atan = top(math.atan)

    print(acos(-1), acos(0), acos(1))
    --> =4.0	2.0	0.0

    print(asin(-1), asin(0), asin(1))
    --> =-2.0	0.0	2.0

    print(atan(-1), atan(0), atan(1))
    --> =-1.0	0.0	1.0

    print(math.atan(1, 0) == math.pi/2)
    --> =true
end

do
    checknumarg(math.sqrt)
    --> =ok

    for i = 1, 5 do
        print(math.floor(1000*math.sqrt(i)))
    end
    --> =1000
    --> =1414
    --> =1732
    --> =2000
    --> =2236
end

do
    print(math.tointeger(56.0))
    --> =56

    print(math.tointeger("-123"))
    --> =-123

    print(math.tointeger({}))
    --> =nil

    print(math.tointeger(true))
    --> =nil
end

do
    print(math.type("123"))
    --> =nil

    print(math.type(123))
    --> =integer

    print(math.type(123.0))
    --> =float

    print(math.type(nil))
    --> =nil
end

do
    print(math.ult(1, 2))
    --> =true

    print(math.ult(-1, -2))
    --> =false

    print(math.ult(-1, 2))
    --> =false
end

do
    print(math.fmod(5, 2))
    --> =1

    print(math.fmod(-6, -6) == 0, math.fmod(-6.0, -6) == 0)
    --> =true	true

    print(pcall(math.fmod))
    --> ~false\t.*2 arguments needed

    print(pcall(math.fmod,"2", "a"))
    --> ~false\t.*expected numeric arguments

    print(pcall(math.fmod, 3, 0))
    --> ~false\t.*attempt to perform 'n%0'

    -- The result has the sign of the first argument, unlike that of %
    print(math.fmod(-5, 3), math.fmod(5, -3), math.fmod(-5, -3), math.fmod(5, 3))
    --> =-2	2	-2	2
    print(math.fmod(-5.5, 3), math.fmod(5.5, -3), math.fmod(-5, 3.5), math.fmod(5, -3.5))
    --> =-2.5	2.5	-1.5	1.5
    print(math.fmod(-90, 360), math.fmod(-450.0, 360), math.fmod(-1, math.huge))
    --> =-90	-90.0	-1.0
    print(math.fmod(math.mininteger, -1), math.fmod(math.mininteger, math.maxinteger))
    --> =0	-1
    print(math.fmod(1, 0.0) ~= math.fmod(1, 0.0))
    --> =true
end

do
    for _, n in ipairs({1, 10, 1000, 0.5, -1}) do
        print(math.ldexp(math.frexp(n)))
    end
    --> =1.0
    --> =10.0
    --> =1000.0
    --> =0.5
    --> =-1.0

    print(math.frexp(64))
    --> ~0.5\t7
    print(math.frexp(0))
    --> ~0\t0
    print(math.frexp(inf))
    --> ~inf\t0
    print(math.frexp(-inf))
    --> ~-inf\t0
end

do
    -- Extreme exponents saturate: the result is the same 0 or inf that any
    -- exponent past the float64 range gives.
    print(math.ldexp(2.0, math.maxinteger), math.ldexp(-2.0, math.maxinteger))
    --> =inf	-inf

    print(math.ldexp(0.5, math.mininteger), math.ldexp(4.0, -100000))
    --> =0.0	0.0

    print(math.ldexp(1.0, 1023) == 2.0^1023, math.ldexp(1.0, 1024))
    --> =true	inf
end

-- nil for an optional argument is the same as leaving it out.
do
    print(math.log(8, nil) == math.log(8), math.atan(1, nil) == math.atan(1))
    --> =true	true

    print(pcall(math.randomseed, 1, nil))
    --> =true	1	0
end
