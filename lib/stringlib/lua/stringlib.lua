local function errtest(f)
    return function(...)
        local ok, err = pcall(f, ...)
        if ok then
            print"OK"
        else
            print(err)
        end
    end
end

do
    local s = "hello"
    print(string.byte(s))
    --> =104

    print(string.byte(s, -1))
    --> =111

    print(string.byte(s, 2, 4))
    --> =101	108	108

    print(string.byte(s, -5, 2))
    --> =104	101
    
    print(string.byte(s, -2, -1))
    --> =108	111

    -- Byte can also be called as a method on strings
    print(s:byte(3))
    --> =108

    local errbyte = errtest(string.byte)

    errbyte()
    --> ~value needed

    errbyte({})
    --> ~must be a string

    errbyte("xxx", true)
    --> ~must be an integer

    errbyte("xxx", 1, {})
    --> ~must be an integer
end

do
    print(string.char(65, 66, 67))
    --> =ABC

    local errchar = errtest(string.char)

    errchar(-1)
    --> ~out of range

    errchar(256)
    --> ~out of range

    errchar(1, 2, "x")
    --> ~must be integers
end

do
    print(string.len("abc"), string.len(""))
    --> =3	0

    errtest(string.len)()
    --> ~value needed

    errtest(string.len)({})
    --> ~must be a string
end

do
    local s = "ABCdef123"
    print(s:lower())
    --> =abcdef123

    print(s:upper())
    --> =ABCDEF123

    errtest(string.lower)()
    --> ~value needed

    errtest(string.lower)({})
    --> ~must be a string

    errtest(string.upper)()
    --> ~value needed

    errtest(string.upper)({})
    --> ~must be a string
end

do
    local s = "xy"
    for i = 0, 3 do
        print(s:rep(i))
    end
    --> =
    --> =xy
    --> =xyxy
    --> =xyxyxy

    for i = 0, 3 do
        print(s:rep(i, "--"))
    end
    --> =
    --> =xy
    --> =xy--xy
    --> =xy--xy--xy

    local errrep = errtest(string.rep)

    errrep()
    --> ~2 arguments needed

    errrep({}, 2)
    --> ~must be a string

    errrep("xx", {})
    --> ~must be an integer

    print(string.rep("xx", -1) == "", string.rep("xx", math.mininteger, ",") == "")
    --> =true	true

    errrep("xx", -1, {})
    --> ~must be a string

    errrep("x", 2, {})
    --> ~must be a string

    errrep("xxxxxxxxxx", 1 << 62)
    --> ~overflow

    errrep("xx", 1 << 62, ";")
    --> ~overflow

    -- These sizes don't overflow, but no string can be that large.
    errrep("x", 1 << 62)
    --> ~resulting string too large

    errrep("x", 1 << 62, "")
    --> ~resulting string too large

    errrep("", 1 << 62, "x")
    --> ~resulting string too large
end

do
    -- rep copies what it has already built, up to 8KB at a time.  Check it
    -- against table.concat for sizes on both sides of that.
    local function check(s, sep, n)
        local t = {}
        for i = 1, n do
            t[i] = s
        end
        local r = sep and s:rep(n, sep) or s:rep(n)
        if r ~= table.concat(t, sep or "") then
            print("wrong", #s, sep, n)
        end
    end
    for _, s in ipairs{"", "x", "abc", ("0123456789"):rep(819), ("0123456789"):rep(820)} do
        for _, sep in ipairs{false, "", ",", "<->"} do
            for _, n in ipairs{2, 3, 4, 5, 8, 9, 100, 2731, 8191, 8192, 8193} do
                if #s < 100 or n <= 9 then
                    check(s, sep, n)
                end
            end
        end
    end
    print("done")
    --> =done
end

do
    local s = "EGASSEM TERCES"
    print(s:reverse())
    --> =SECRET MESSAGE

    print(string.reverse("12345"))
    --> =54321

    errtest(string.reverse)()
    --> ~value needed

    errtest(string.reverse)({})
    --> ~must be a string
end

do
    local s = "abc"
    for i = -4, 4 do
        print(s:sub(i))
    end
    --> =abc
    --> =abc
    --> =bc
    --> =c
    --> =abc
    --> =abc
    --> =bc
    --> =c
    --> =

    print(s:sub(2, 3))
    --> =bc

    print(s:sub(3, 6))
    --> =c

    local subtest = errtest(string.sub)

    subtest()
    --> ~2 arguments needed

    subtest({}, 2)
    --> ~must be a string

    subtest("x", {})
    --> ~must be an integer

    subtest("xxx", 1, true)
    --> ~must be an integer
end

do
    local function pf(...)
        print(string.format(...))
    end
    
    local errf = errtest(string.format)

    pf("%s=%f", "pi", 3.14)
    --> =pi=3.140000

    pf("-%s-%s-%s", nil, true, false)
    --> =-nil-true-false

    pf("%% %q %%", [["hello"	123]])
    --> =% "\"hello\"\t123" %

    pf("%d//%5d//%-5d//%+d//%05d", 10.0, "10", 10, 10, 10)
    --> =10//   10//10   //+10//00010

    pf("%.2f~~%5.2f~~%-5.2f~~%+.2f~~%05.2f", 3.14, "3.14", 3.14, 3.14, 3.14)
    --> =3.14~~ 3.14~~3.14 ~~+3.14~~03.14

    -- To many values is OK
    pf("%s", 1, 2, 3)
    --> =1

    pf("%c", 65)
    --> =A

    errf("%c")
    --> ~not enough values

    errf("%c", {})
    --> ~invalid value

    errf("%d", "hello")
    --> ~invalid value

    pf("-%u-", 55)
    --> =-55-

    pf("%i", -12)
    --> =-12

    pf("%x", 255)
    --> =ff

    errf("%e")
    --> ~not enough values

    errf("%e", false)
    --> ~invalid value

    errf('"%s"')
    --> ~not enough values

    local t = {}
    setmetatable(t, {__tostring=function() error("bad", 0) end})
    errf("%s", t)
    --> =bad

    errf("%q")
    --> ~not enough values

    pf("[%q]", nil)
    --> =[nil]

    errf("%q", {})
    --> ~no literal

    pf("%q %q %q", false, 1, 1.5)
    --> =false 1 1.5

    print(pcall(pf, "%10q", 2))
    --> ~false\t.*cannot have modifiers

    errf("%t")
    --> ~not enough values

    pf("This is %t", true)
    --> =This is true

    errf("%t", 1)
    --> ~invalid value

    errf("%z")
    --> ~invalid format string

    -- The format string ends in the middle of a conversion
    errf("%")
    --> ~invalid format string

    errf("%", 1)
    --> ~invalid format string

    errf("%d %-5.2", 1)
    --> ~invalid format string

    -- Not enough values is not OK
    print(pcall(pf, "%s %d", 1))
    --> ~^false\t.*$

    errf()
    --> ~value needed

    errf({})
    --> ~must be a string

    -- New in Lua 5.4: %p formatting

    local function ps(x) return string.format("%p", x) end

    local t = {}
    pf("=%p=", t)
    --> ~=0x[0-9a-f]+=

    local tp = ps(t)
    t.x = "something"
    print(ps(t) == tp)
    --> =true

    pf("%p", 1)
    --> =(null)
    pf("%p", true)
    --> =(null)
    pf("%p", 2.5)
    --> =(null)
    pf("%p", nil)
    --> =(null)

    pf("=%p=", "hello")
    --> ~=0x[0-9a-f]+=

    pf("=%p=", print)
    --> ~=0x[0-9a-f]+=

    print(ps(print) == ps(print))
    --> =true

    pf("=%p=", coroutine.running())
    --> ~=0x[0-9a-f]+=

    errf("%p")
    --> ~not enough values

    errf("%s %p", "x")
    --> ~not enough values

    print(ps(coroutine.running()) == ps(coroutine.running()))
    --> =true

    pf("=%p=", io.stdout)
    --> ~=0x[0-9a-f]+=

    print(ps(io.stdout) == ps(io.stdout))
    --> =true

    print(ps(io.stdout) == ps(io.stdin))
    --> =false

    pf("=%p=", pf)
    --> ~=0x[0-9a-f]+=

    print(ps(pf) == ps(pf))
    --> =true

    print(ps(pf) == ps(ps))
    --> =false

    -- In Lua 5.4 infinite floats parse to out of range float literals
    pf("%q,%q", math.huge, -math.huge)
    --> =1e9999,-1e9999

    pf("%q", 0/0)
    --> =(0/0)
end

do
    local function dl(...)
        return load(string.dump(...))
    end
    
    local function f(x)
        print(string.format("%s squared is %s", x, x*x))
    end

    print(type(string.dump(f)))
    --> =string

    dl(f)(2)
    --> =2 squared is 4

    dl(f, true)(10)
    --> =10 squared is 100

    local function g(x)
        return function(y)
            print("Working...")
            return x + y + 2
        end
    end

    print(dl(g)(3)(5))
    --> =Working...
    --> =10

    local errd = errtest(string.dump)

    errd()
    --> ~value needed

    errd(true)
    --> ~must be a lua function
end

do
    -- Positions beyond the platform's int range clamp to the string's ends;
    -- they must not wrap to small positions.
    print(string.sub("hello", math.maxinteger) == "")
    --> =true

    print(string.sub("hello", math.mininteger, math.maxinteger))
    --> =hello

    print(("hello"):sub(2, math.mininteger) == "")
    --> =true

    print(string.byte("abc", math.mininteger, math.maxinteger))
    --> =97	98	99

    print(string.rep("", math.maxinteger) == "")
    --> =true

    -- An empty string with an empty separator gives an empty result at once,
    -- however large the count.
    print(string.rep("", math.maxinteger, "") == "")
    --> =true

    -- Like C's printf, %c keeps the low byte.
    print(string.format("%c%c", 256 + 65, -191))
    --> =AA
end

do
    -- Integers are formatted with all 64 bits on every platform.
    print(string.format("%q", math.maxinteger))
    --> =9223372036854775807

    print(string.format("%q", 1 << 40))
    --> =1099511627776

    print(string.gsub("x", "x", {x = 1 << 40}))
    --> =1099511627776	1
end

do
    -- A number is converted to a string where a string is expected.
    print(string.upper(12), string.upper(1.5), string.len(1/3))
    --> =12	1.5	19

    print(("x"):rep(2, 1.5), string.rep(1, 3), string.reverse(123))
    --> =x1.5x	111	321

    print(string.sub(12345, 2, 3), string.byte(7), string.format(12))
    --> =23	55	12

    print(string.find(1234, 23))
    --> =2	3

    print(string.gsub(1111, 1, 2))
    --> =2222	4

    print(pcall(string.upper, true))
    --> ~false	.*must be a string
end

-- nil for an optional argument is the same as leaving it out.
do
    print(string.rep("x", 3, nil))
    --> =xxx

    print(string.sub("abc", 2, nil))
    --> =bc

    print(string.byte("abc", nil))
    --> =97

    print(string.byte("abc", 2, nil))
    --> =98

    print(string.byte("abc", nil, 2))
    --> =97	98

    print(string.unpack("b", "a", nil))
    --> =97	2

    print(string.find("a.c", ".", nil))
    --> =1	1

    print(string.find("a.c", ".", nil, true))
    --> =2	2

    print(string.match("abc", "%w", nil))
    --> =a

    print(string.gmatch("abc", "%w", nil)())
    --> =a

    print(string.gsub("abc", "%w", "x", nil))
    --> =xxx	3

    -- But not for one that is needed.
    print(pcall(string.sub, "abc", nil))
    --> ~^false\t.*#2 must be an integer
end
