/*
The compiler deceides at build time whether a value lives on the goroutine's stack (cheap, freed automatically when the function returns)
or on the heap (managed by GC). this decision is called escape analysis. You don't choose with "new" or "&".
A value escapes to the heap when the compiler can't prove it won't outlive the function.
*/
package main
import "fmt"

func  onStack() int {
	x := 42		// stays on stack
	return x
}

func onHeap() *int {
	x := 42 		// escapes: pointer outlives the function
	return &x
}
 func main() { }

/*
Goroutine stacks start small (2KB) and grow on demand. When a stack overflows, the runtime allocates a larger one and copies the old stack into it.
This is why pointer's into the stack are never exposed to user code, and why spawning many goroutines is cheap.

*/

// ------ THE HEAP ALLOCATOR ------
/*
The allocator decends from Google's TCMalloc. Its goal is to make most allocations lock-free. 
It has 3 layers:
1. mcache -> per p (logical processor) No lock needed. Serves most small allocations.
2. mcentral -> One per size class,shared. REfills an mcache when its spans run out.
3. mheap -> Global, Owns all pages and gets memory from the OS in large arenas
*/

// ------ THE GARBAGE COLLECTOR ------
/*

GO'S garbage collector is a concurrent, tri-color, mark and sweep collector. It is non-generational 
and non-moving, so objects are never compacted or relocated. 


*/
