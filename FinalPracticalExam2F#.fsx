let applyTwice f x = f (f x)
printfn "%d" (applyTwice (fun x -> x * 3) 5)

let add x y = x + y
let addTen = add 10
printfn "%A" (List.map addTen [1; 2; 3])

[1 .. 6] |> List.filter (fun x -> x % 2 = 1) |> List.map (fun x -> x * x) |> List.sum |> printfn "%d"
//OutPut:45
//[11; 12; 13]
//35
