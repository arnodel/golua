--
-- const tests
--

local function test(src)
    local res, err = load(src)
    if res ~= nil then
        print(pcall(res))
    else
        print(false, err)
    end
end

test[[
    local foo <const> = 25
    return foo
]]
--> =true	25

test[[
    local foo <const> = "hello"
    foo = "bye"
]]
--> ~false\t.*attempt to reassign constant variable 'foo'

test[[
    local foo <const> = 25
    local foo = foo + 2
    return foo
]]
--> =true	27

test[[
    local foo, bar <const> = 25, 32
    do
        local bar
        bar = 72
    end
    foo = foo + 2
    bar = bar - 1
    return foo + bar
]]
--> ~false\t.*attempt to reassign constant variable 'bar'

test[[
    local x <const> = 2
    local function foo()
        x = 3
        return x
    end
    return foo()
]]
--> ~false\t.*attempt to reassign constant variable 'x'

--
-- to-be-closed tests
--

test[[
    local x <close> = nil
    x = 3
]]
--> ~false\t.*attempt to reassign constant variable 'x'

test[[
    local x <close> = 1
]]
--> ~false\t.*to be closed value missing a __close metamethod

function make(msg, err)
    t = {}
    setmetatable(t, {__close = function (x, e) 
        if e ~= nil then
            print(msg, e)
        else
            print(msg)
        end
        if err ~= nil then 
            error(err)
        end
    end})
    return t
end

do
    local x <close> = make("x")
    print("a")
end
print("b")
--> =a
--> =x
--> =b

do
    local x <close> = make("x")
    local y <close> = make("y")
end
--> =y
--> =x

do
    local x <close>, y <close> = make("aa"), make("bb")
end
--> =bb
--> =aa

-- errors in close metamethods.  If a one produces an error, it looks like the
-- next one is fed that error.
pcall(function()
    local x <close> = make("x")
    local y <close> = make("y", "YY")
    local z <close> = make("z")
    local t <close> = make("t", "TT")
    error("ERROR")
end)
--> ~t\t.*ERROR
--> ~z\t.*TT
--> ~y\t.*TT
--> ~x\t.*YY

-- A function to test to-be-closed variables
local s
function mk(a)
    t = {}
    s = s .. '+' .. a
    setmetatable(t, {__close = function () s = s .. '-' .. a end})
    return t
end

-- How it works
do
    s = "start"
    local v <close> = mk("bob")
    print(s)
    --> =start+bob
end
print(s)
--> =start+bob-bob

do
    s = "start"
    local function f()
        local a <close> = mk("a")
        for i = 1, 3 do
            local b <close> = mk("b"..i)
        end
        do
            local c <close> = mk("c")
            do
                local d <close> = mk("d")
                return
            end
        end
    end
    f()
    print(s)
    --> =start+a+b1-b1+b2-b2+b3-b3+c+d-d-c-a
end

do
    s = "start"
    local function f(n)
        local x <close> = mk("x"..n)
        if n > 0 then
            f(n - 1)
        else
            error("stop")
        end
    end
    print(pcall(f, 3))
    --> ~false\t.*: stop
    print(s)
    --> =start+x3+x2+x1+x0-x0-x1-x2-x3
end

do
    print(pcall(function()
        local x <close> = {}
        print"we don't get to here"
    end))
    --> ~false\t.*missing a __close metamethod

    print(pcall(function()
        local x <close> = mk("x")
        getmetatable(x).__close = nil
        local x <close> = make("haha")
        print"we get here"
    end))
    --> =we get here
    --> =haha
    --> ~false\t.*missing a __close metamethod

end

-- close actions are run before return debug hooks.  The test below shows that
-- because 'myfunction' is output.
do
    local function myfunction()
        local function close()
            debug.sethook(function()
                print(debug.getinfo(2).name)
            end, "r")
        end
        local t = {}
        setmetatable(t, {__close=close})
        local x <close> = t
    end
    myfunction()
    --> =sethook
    --> =close
    --> =myfunction
    debug.sethook()
end

-- Tail calls are disabled when there are pending to-be-closed variables.
do
    s = "start"
    local function g()
        local y <close> = mk("y")
    end
    local function f()
        local x <close> = mk("x")
        return g() -- This isn't a tail call
    end
    f()
    print(s)
    --> =start+x+y-y-x
    -- x is closed after y, showing that g() wasn't a tail-call.
end

-- A copy of a local keeps its value when the local, or the copy, is assigned to
-- afterwards.  The compiler reads the local instead of its copy where it can, and
-- a branch in between makes it work that out from one block of code to the next.
do
    local function setlocal(x, cond)
        local copy = x
        x = "changed"
        if cond then print("branch") end
        return copy, x
    end
    print(setlocal("x", true))
    --> =branch
    --> =x	changed

    local function setcopy(x, cond)
        local copy = x
        copy = "changed"
        if cond then print("branch") end
        return copy, x
    end
    print(setcopy("x", true))
    --> =branch
    --> =changed	x

    local function nobranch(x)
        local copy = x
        copy = copy .. "!"
        return copy, x
    end
    print(nobranch("x"))
    --> =x!	x
end
