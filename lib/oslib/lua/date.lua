print(pcall(os.date))
--> ~true\t.*

local t = os.time({year=2008, month=1, day=11})
print(os.date("%Y-%m-%d", t))
--> =2008-01-11

local tt = os.date("*t", t)

print(tt.year .. "-" .. tt.month .. "-" .. tt.day)
--> =2008-1-11

-- nil for an optional argument is the same as leaving it out.
do
    print(type(os.date(nil)), type(os.date(nil, 0)), #os.date("!%Y", nil))
    --> =string	string	4

    print(math.type(os.time(nil)))
    --> =integer

    print(os.setlocale(nil))
    --> =C
end
