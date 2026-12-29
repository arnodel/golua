-- A function that takes a number accepts a string that can be converted to one.
-- It charges CPU for reading the string.

local digits = ("0"):rep(4000) .. "1"

local function test(f, ...)
    local tight = runtime.callcontext({kill={cpu=500}}, f, ...)
    local loose = runtime.callcontext({kill={cpu=5000}}, f, ...)
    print(tight, loose)
end

-- One integer, one float, and those that keep the type of their argument.
test(math.ult, 1, digits)
--> =killed	done
test(math.sqrt, digits)
--> =killed	done
test(math.abs, digits)
--> =killed	done
test(math.ceil, digits)
--> =killed	done
test(math.floor, digits)
--> =killed	done
test(math.fmod, digits, 2)
--> =killed	done
test(math.fmod, 2, digits)
--> =killed	done

-- A string that is not a number has to be read too.
test(pcall, math.floor, ("a"):rep(4000))
--> =killed	done

-- Numbers and short strings cost nothing extra.
local function used(...)
    return runtime.callcontext({kill={cpu=1000}}, ...).used.cpu
end
print(used(math.floor, 1.5) == used(math.floor, "1.5"))
--> =true
