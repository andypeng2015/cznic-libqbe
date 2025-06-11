<style>
code {background:#F6F8FA}
table {background:#ddd}
tfoot {font-weight:bold}
</style>

[https://g.co/gemini/share/e1b9fc0e9351](https://g.co/gemini/share/e1b9fc0e9351)

# **Precise Frame Size Computation for Go Assembler Functions (ABI0)**

The TEXT directive in Go assembly is the cornerstone for defining functions, encapsulating not only the executable instructions but also critical metadata regarding the function's stack frame and argument handling. Its syntax, TEXT symbol, flags, $F-A, dictates the function's symbol, applicable operational flags, its frame size (F), and the size of its arguments (A). Understanding the precise method for calculating F and A is paramount for writing correct and efficient Go assembly code that interoperates seamlessly with the Go runtime and adheres to the Application Binary Interface, specifically ABI0 for handwritten assembly.

## **1\. Introduction to Go Assembler's TEXT Directive**

### **1.1. Overview of the TEXT symbol, flags, $F-A Syntax**

The TEXT directive serves to declare a function symbol and delineate the subsequent assembly instructions that constitute the function's body.1 For instance, a declaration like TEXT runtime·myfunction(SB), NOSPLIT, $24-8 defines runtime·myfunction, specifies the NOSPLIT flag, a frame size (F) of 24 bytes, and an argument size (A) of 8 bytes. The $F-A component is a conventional notation rather than a mathematical subtraction.1 It distinctly provides two crucial pieces of information: F represents the size of the stack frame allocated by the current function for its own use, while A specifies the size of the arguments passed by the caller, which reside on the caller's stack frame.1 This syntax forms a foundational contract, communicating the function's stack requirements and its expectations regarding caller-provided arguments to the assembler, linker, and runtime system.

### **1.2. The Significance of Precise F (Frame Size) and A (Argument Size) in Go Assembly (ABI0)**

The accurate determination of F and A is not merely a syntactic formality; it is essential for correct stack management, enabling proper function linkage, and ensuring reliable interaction with the Go runtime environment, particularly for mechanisms like stack unwinding during panics and garbage collection.1 The frame size F defines the memory region the current function carves out on the stack for its local variables, saved registers, and space for arguments to functions it subsequently calls. The argument size A informs the current function about the total size of the block of incoming arguments (and potentially stack-based return value slots) provided by its caller.

For functions that do not specify the NOSPLIT flag, the argument size A must be explicitly provided.1 The go vet tool can validate the correctness of A for assembly functions that have a corresponding Go language prototype, comparing the assembly declaration against the Go signature.1 This validation underscores the importance of A as a verifiable part of the function's interface. In cases where the argument size is unknown at compile time, such as with C variadic functions or assembly code lacking an explicit specification, a special constant ArgsSizeUnknown (defined as 0x80000000) can be used internally by the compiler and linker, though this is not typically set directly by assembly programmers.3

The context for this discussion is Go's stable ABI, known as ABI0. This ABI is predominantly stack-based for argument and result passing, especially for functions written in assembly.4 This contrasts with the newer, evolving ABIInternal, which is register-based.4 The rules for computing F and A in handwritten assembly are therefore rooted in the conventions of this stable, stack-oriented ABI0.

## **2\. Defining F (Frame Size) and A (Argument Size) in ABI0**

### **2.1. Formal Definitions**

* **A (Argument Size):** This value represents the total size, in bytes, of all incoming arguments passed by the function's caller, plus any space pre-allocated by the caller on its own stack frame for stack-based return values of the current function.1 These arguments and return slots are located on the *caller's* stack frame and are accessed by the current function using positive offsets from the Frame Pointer (FP) pseudo-register. For example, in $24-8, A is 8 bytes.1 A concrete illustration is provided where an 8-byte argument size corresponds to a single 64-bit pointer argument.8  
* **F (Frame Size):** This value signifies the total size, in bytes, of the stack frame that the *current* function allocates for its own operational needs. This space is created by decrementing the Stack Pointer (SP). The components of F include:  
  1. Space for all local variables declared within the function.  
  2. Space for saving the values of any callee-saved registers that the function modifies during its execution.  
  3. Space allocated for passing arguments to other functions that the current function calls. This must be sufficient for the largest set of arguments of any single callee.  
  4. Any necessary padding bytes to ensure that the stack pointer adheres to the architecture-specific alignment requirements before making further function calls.

It is important to distinguish F from A. F does *not* include the space for incoming arguments or stack-based return values, as this is accounted for by A and resides on the caller's frame.1 A statement in one source 8 suggests "The frame size appears to include the parameters from the caller's frame as well as the return value from the current frame." This should be interpreted as the total span of memory relevant to the function's execution context, including what it accesses via FP and what it allocates for itself via SP. However, the $F-A syntax itself and primary documentation 1 clearly separate F (callee's allocation) from A (caller's allocation for args/returns). The most consistent interpretation is that F is strictly the size of the callee's own stack allocation.

### **2.2. Conceptual Relationship with SP (Stack Pointer) and FP (Frame Pointer) Pseudo-Registers**

Go assembly utilizes two key pseudo-registers for stack manipulation, FP and SP, which embody a duality in stack access:

* **FP (Frame Pointer):** This is a virtual frame pointer. It is used as a base register to access incoming function arguments and any pre-allocated slots for return values.1 These are located at positive offsets from FP. For example, on a 64-bit system, first\_arg+0(FP) refers to the first argument, and second\_arg+8(FP) refers to the second argument.1 The assembler mandates that a symbolic name (like first\_arg) be used in conjunction with FP when referencing these locations.1 FP effectively looks "up" the stack (towards higher memory addresses) into the caller-provided argument block defined by A.  
* **SP (Stack Pointer):** This is a virtual stack pointer used to reference local variables and the space for outgoing arguments being prepared for subsequent function calls.1 It conceptually points to the top of the current function's local stack frame (which is the lowest memory address after the frame is allocated, as stacks typically grow downwards). References to these stack locations use negative offsets from SP, within the range \[-framesize, 0).1 For instance, local\_var-8(SP) would access a local variable. SP looks "down" the stack into the region of F bytes allocated by the current function.

The dollar sign ($) prefixed to F and A in the TEXT directive (e.g., $24-8) indicates that these are literal constant values provided to the assembler and linker, not memory addresses or register names to be dereferenced.1

## **3\. Calculating A (Argument Size)**

The argument size A is a critical piece of information that the callee uses to understand the structure of data passed by its caller. Its calculation involves summing the sizes of all incoming arguments and any space allocated by the caller for stack-based return values, while respecting alignment rules.

### **3.1. Accounting for Incoming Arguments**

The primary component of A is the sum of the sizes of all incoming arguments passed by the caller.1 The types, order, and thus sizes of these arguments are dictated by the function's Go prototype, if one exists. For functions written purely in assembly without a Go prototype, the argument structure is defined by convention. The go vet tool leverages the Go prototype, when available, to verify the correctness of the declared A value in the assembly TEXT directive.1 This capability of go vet implies that there is a deterministic method, known to the Go compiler and vet, for calculating A based on a function signature.

### **3.2. Layout of Multiple Arguments (ABI0 \- Stack-Based)**

Go's ABI0 is predominantly stack-based for argument passing in assembly functions.4 Arguments are pushed onto the stack by the caller in the order they are declared in the function signature. Each argument's size and its specific alignment requirement must be considered. The Go compiler ensures proper alignment when it generates code to call functions. When writing assembly, the caller is responsible for adhering to these alignment conventions.

While detailed ABIInternal documents describe sophisticated register and stack assignment algorithms 4, the principles of laying out a sequence of typed fields on the stack are relevant. The general formula offset(S, i) \= align(offset(S, i-1) \+ sizeof(t\_(i-1)), alignof(t\_i)) 11 (where align(value, alignment) rounds value up to a multiple of alignment) illustrates how fields are packed. For ABI0, which can be thought of as ABIInternal with zero registers available for argument passing 4, a similar sequential, alignment-respecting packing occurs on the stack. The underlying type alignment guarantees provided by unsafe.Alignof 12 also influence this packing, as the size of any Go type is guaranteed to be a multiple of its alignment.

### **3.3. Inclusion of Space for Stack-Based Return Values**

Go functions can return multiple values. In ABI0, if these return values are passed back via the stack (rather than registers), the *caller* is responsible for allocating space for these return values on its own stack frame *before* calling the callee.7 From the callee's perspective, this pre-allocated space for return values is part of the argument block whose total size is A. The callee writes its results into these caller-provided slots. The size and alignment of these return value slots therefore also contribute to the total A. This means A represents the callee's view of the entire communication block prepared by the caller, encompassing both input parameters and output result slots.

### **3.4. Word Alignment and Specific Types on amd64/arm64**

On 64-bit architectures like amd64 and arm64, arguments and return value slots are typically aligned to a word boundary, which is 8 bytes.1 For instance, 8(FP) denotes the second 8-byte slot on a 64-bit machine.1  
There are specific considerations for certain types:

* A "gotcha" noted for amd64 is that while int32 arguments might be word-aligned, return values are stated to "always start at a dword aligned offset on 64bit system".2 On a 64-bit system, "dword aligned" is typically synonymous with 8-byte alignment (a 64-bit word).  
* The sizes of common Go composite types also dictate their contribution to A 7:  
  * string: Comprises two words (a pointer to the byte data and an integer length).  
  * Slices (T): Comprise three words (a pointer to the backing array, an integer length, and an integer capacity).  
  * Interfaces (interface{} or specific interface types): Comprise two words (one for type information, often a pointer to an itab or type descriptor, and one for the data or a pointer to the data).

The value of A is determined by the function's signature and is therefore constant for all calls to that function; it is not a dynamic value. It is declared statically in the TEXT directive.

The following table outlines how A can be systematically calculated:

**Table 1: Example Calculation of A (Argument Size)**

| Component | Go Type | Size (bytes) | Alignment (bytes) | Offset from FP (bytes) | Notes |
| :---- | :---- | :---- | :---- | :---- | :---- |
| Incoming Arg 1 | int64 | 8 | 8 | arg1+0(FP) |  |
| Incoming Arg 2 | \*MyStruct | 8 | 8 | arg2+8(FP) | Pointers are word-sized. |
| Incoming Arg 3 | string | 16 | 8 | arg3+16(FP) | 2 words: data pointer (8B), length (8B). |
| Return Slot 1 | bool | 1 | 1 | ret1+32(FP) | Caller allocates; callee writes. Actual offset depends on packing. |
| Padding for Ret2 | \- | 7 | \- | \- | To align Ret2 to 8 bytes if Ret1 ends at an unaligned offset. |
| Return Slot 2 | error | 16 | 8 | ret2+40(FP) | Interface: type (8B), value (8B). |
| **Total A (Example)** |  | **56** |  |  | Sum of sizes, respecting alignment. |

*Note: The offsets and total A in the table are illustrative. Actual packing depends on the precise sequence and alignment rules the Go compiler follows for ABI0. The key is that each component's size and alignment is considered sequentially.*

## **4\. Calculating F (Frame Size)**

The frame size F represents the total contiguous block of memory that the current function reserves on the stack for its exclusive use. This space is established by decrementing the hardware stack pointer. F must be meticulously calculated to accommodate all local storage needs, requirements for calling other functions, and adherence to architectural stack alignment rules.

### **4.1. Core Components of the Stack Frame (F)**

The calculation of F involves summing the space required for several distinct purposes:

#### **4.1.1. Space for Local Variables**

This includes the aggregate size of all local variables declared within the function. The size and alignment requirement of each local variable must be taken into account, and padding bytes may need to be inserted between them to ensure each variable is correctly aligned. These local variables are typically accessed using negative offsets from the SP pseudo-register (e.g., x-8(SP)).1 If the NO\_LOCAL\_POINTERS pseudo-instruction is used, it serves as an assertion to the runtime that the local stack frame does not contain any pointers to heap-allocated objects, which is crucial for garbage collection.10

#### **4.1.2. Space for Outgoing Arguments (Call Frame Allocation)**

A function that calls other functions (a non-leaf function) must reserve space within its own stack frame to pass arguments to its callees.7 This reserved area, often called the outgoing argument region, must be large enough to accommodate the argument block (i.e., the A value) of the callee that requires the *most* argument space. Before each CALL instruction, the calling function populates this region with the appropriate arguments for the specific callee. This principle of the caller reserving space is fundamental to stack-based calling conventions 4, and in ABI0, this space contributes to the caller's F. Determining this maximum can be complex, as it requires an analysis of all functions called by the current assembly function and their respective argument sizes.

#### **4.1.3. Space for Saved Callee-Saved Registers**

If the current function utilizes any CPU registers that are designated as "callee-saved" by the ABI0 for the target architecture, it bears the responsibility of preserving their original values. This typically involves pushing these registers onto the stack upon function entry and restoring them before function exit. The cumulative size of these saved registers contributes to F. The exact list of callee-saved registers is architecture-dependent and ABI-specific.

#### **4.1.4. Padding for Overall Stack Frame Alignment**

After summing the space for local variables, the maximum outgoing argument area, and any saved callee-saved registers, additional padding bytes might be necessary. This padding ensures that the total frame size F itself, or more critically, the stack pointer after F bytes have been allocated, conforms to the architecture's mandatory stack alignment rules, particularly before any subsequent CALL instructions are executed.

### **4.2. Stack Alignment Rules (ABI0)**

Stack alignment is a critical architectural constraint that impacts performance and correctness, especially for instructions that operate on multi-byte data types (e.g., SSE instructions on amd64).

* amd64:  
  The prevalent convention for amd64 (like the System V ABI, which Go's ABI0 often aligns with for interoperability though it remains distinct) requires the stack pointer (RSP) to be 16-byte aligned prior to executing a CALL instruction.14 The CALL instruction itself pushes an 8-byte return address onto the stack. Consequently, upon entry into a callee function, RSP is typically at an address (16\*N \+ 8). The callee must then adjust its stack frame (defined by F) such that RSP is restored to a 16-byte boundary (16\*M) before it makes any of its own CALL instructions. If F includes saving RBP (8 bytes), and the stack pointer was 16N+8 on entry, an F that is a multiple of 16 bytes will result in RSP being 16K+8 \- 8 \= 16K after saving RBP and before allocating the rest of the frame, maintaining the 16N+8 state relative to the new RBP. More simply, if SP is 16N+8 on entry, the callee needs to subtract an odd multiple of 8 to make SP 16M before a call (e.g., F \= 16X \+ 8).  
  The Go runtime's internal ABI (ABIInternal) documentation notes an 8-byte alignment for RSP on amd64 4, but this might pertain to general stack pointer state within ABIInternal rather than the stricter pre-CALL alignment for ABI0.  
* arm64:  
  The arm64 architecture enforces a stricter stack alignment rule: the stack pointer (RSP) must be 16-byte aligned at all times.4 This is an architectural mandate, not just a pre-call convention. As a result, the frame size F for any arm64 function must always be a multiple of 16 bytes. This often necessitates padding. For example, even if a frame only logically requires 8 bytes for a saved register, it might be part of a 16-byte allocation to maintain alignment.15 The PCALIGN directive can also be used to ensure code alignment, which is distinct from stack alignment but often relevant in performance-sensitive arm64 code.16

### **4.3. Callee-Saved Registers (ABI0)**

Callee-saved registers are those that a called function (callee) must preserve if it uses them. The caller can assume that the values in these registers will be unchanged after the callee returns.17

A significant statement from a Go proposal regarding a register-based calling convention asserts that "the current Go ABI has no callee-save registers".20 This implies that Go functions, when calling other Go functions, do not rely on registers being preserved by the callee, which simplifies garbage collection and stack management. However, this needs careful interpretation in the context of handwritten assembly (ABI0):

1. **Assembly function called by Go:** If a Go function calls an assembly function, the assembly function generally does not need to preserve registers *for the Go caller*, as the Go caller doesn't expect it. Exceptions are registers with fixed roles like the stack pointer.  
2. **Assembly function calling other functions:** If the assembly function itself makes calls (to runtime, C, or other assembly), it must save any registers *it* needs to preserve for its own use across these calls, if those registers are clobberable (caller-saved) by the functions it calls.  
3. **Architecturally mandated saves:** Certain registers might be saved as part of a standard frame setup prologue, like BP on amd64 or LR/FP on arm64. These are specific to ABI0's frame linkage.  
* amd64 (ABI0):  
  The Base Pointer (BP) register is documented as callee-save in Go assembly on amd64. The assembler automatically inserts instructions to save BP on entry and restore it on exit if the frame size F is greater than zero and the NOFRAME flag is not used.13 This automated handling means space for BP is implicitly part of a standard frame. If the assembly function uses other registers typically considered callee-saved in other ABIs (e.g., RBX, R12-R15 from SysV ABI 17\) and needs them preserved across calls it makes, it must manually save and restore them, and this space contributes to F.  
* arm64 (ABI0):  
  The standard ARM64 Procedure Call Standard (PCS) designates registers X19-X28 as callee-saved.18 The Frame Pointer R29 (FP) and Link Register R30 (LR) are also effectively callee-saved, as non-leaf functions typically save them in their prologue and restore them in their epilogue. The Go ABI0 prologue for arm64 generally involves saving R30 (LR) and R29 (FP) to the stack.4 For instance, R30 might be stored at 0(RSP) (after RSP adjustment) and R29 at \-8(RSP).4 This space is part of F. If an assembly function uses X19-X28 and calls other functions, it must manage their preservation, adding to F.

The calculation of F is thus a multi-step process: sum the sizes of locals, the maximum outgoing argument block, and any manually saved registers; then add space for architecturally mandated saved registers if a standard frame is being built; finally, round this total up to meet the architecture's stack alignment requirements. This makes F a self-contained unit ensuring the function has all necessary stack space and adheres to ABI constraints.

**Table 2: Components of Frame Size (F)**

| Component | Example Size (bytes) | Alignment (bytes) | Notes |
| :---- | :---- | :---- | :---- |
| Local Variable 1 (int32) | 4 | 4 |  |
| Local Variable 2 (byte slice header) | 24 | 8 | Pointer, len, cap. Padding may be needed after Var 1\. |
| **Subtotal: Locals** | **28 (approx.)** | 8 (max align) | Actual size depends on packing and padding between locals. |
| Max Space for Outgoing Arguments | 32 | 8 | Determined by the callee requiring the largest argument block. Must itself be appropriately aligned (e.g., 8 or 16 bytes). |
| Saved Callee-Saved Register 1 (e.g., RBX on amd64 if manually saved) | 8 | 8 | Only if used by the function and needs preservation across its own calls. |
| Saved RBP (amd64, if F\>0, no NOFRAME) | 8 | 8 | Often automatically handled by assembler prologue. |
| Saved R29/R30 (arm64, if framed non-leaf) | 16 | 8 | Standard prologue for non-leaf, framed functions. |
| **Subtotal: Contents (example amd64 framed)** | **76 (28+32+8+8)** | 8 | Sum of locals, max outgoing args, and saved registers. |
| Padding for Final Stack Alignment | 4 | \- | To round 76 up to 80 (multiple of 16 for amd64 pre-CALL alignment, assuming SP was 16N+8 on entry and F needs to be multiple of 16). |
| **Total F (Example amd64 framed)** | **80** | 16 | Final frame size after alignment. |

*Note: This table is illustrative. Actual sizes depend on the specific function, its locals, its callees, and the target architecture.*

**Table 3: Tentative ABI0 Callee-Saved Registers Requiring Manual Preservation by Assembly**

| Architecture | Register(s) | ABI0 Preservation Rule by Assembly Function | Notes |
| :---- | :---- | :---- | :---- |
| amd64 | RBX, R12, R13, R14, R15 | If used by the assembly function and their values need to survive across *calls made by this assembly function*, they must be manually saved and restored. RBP is automatically handled by the assembler for framed functions.13 | The general Go ABI0 principle is "no callee-saved registers" from the perspective of a Go caller.20 This list applies to an assembly function preserving registers for *its own benefit* across calls it makes. |
| arm64 | X19 \- X28 | If used by the assembly function and their values need to survive across *calls made by this assembly function*, they must be manually saved and restored. R29 (FP) and R30 (LR) are typically saved as part of the standard prologue for non-leaf, framed functions.4 | Similar to amd64, this is for the assembly function's own state preservation across its calls, in light of.20 |

*This table reflects a cautious interpretation. Given 20, an assembly function called by Go generally doesn't need to save registers for its Go caller. The primary concern for manual saving is for registers the assembly function itself needs to preserve across calls it makes to other functions (runtime, C, or other Go assembly).*

## **5\. The Impact of TEXT Flags and Directives**

Several flags in the TEXT directive, defined in textflag.h 1, can modify the default behavior of function prologue generation and stack management, thereby influencing frame size considerations.

### **5.1. NOSPLIT (Value: 4\)**

The NOSPLIT flag instructs the assembler not to insert the standard function prologue that checks if the goroutine's stack needs to be extended.1 This is typically used for small leaf functions, performance-critical sections where stack growth is known not to be an issue, or for the runtime's own stack management routines.1

If NOSPLIT is *not* specified, the argument size A *must* be provided in the $F-A directive, and go vet may check its correctness against a Go prototype.1 If NOSPLIT *is* specified, one source suggests that the F and A values are "ignored".8 However, this "ignored" likely refers to the runtime's stack-splitting mechanism not using these values for its checks. The values F and A remain crucial for the function's own logic: A defines the layout of incoming arguments accessed via FP, and F defines the local stack space. Best practice dictates specifying F and A accurately even with NOSPLIT, as they serve as important documentation and may be used by other tools or for debugging.

### **5.2. NOFRAME (Value: 512\)**

The NOFRAME flag directs the assembler to omit the instructions typically generated for setting up a stack frame, such as saving the caller's frame pointer and the return address (for non-leaf functions), or adjusting the stack pointer to allocate space.13 This flag is *only valid* if the function declares a frame size F of 0 (e.g., TEXT ·fn(SB), NOFRAME, $0-A).13 It is used for very small leaf functions or when the programmer intends to perform custom frame management. An historical usage on ARM, $-4 for frame size, indicated a leaf function not needing to save LR; this has been superseded by NOFRAME, $0.22 With NOFRAME, the responsibility for managing any necessary register saves (like LR if calls are made) and stack discipline falls entirely on the assembly programmer.

### **5.3. PCALIGN Directive (Especially on arm64)**

The PCALIGN directive aligns the subsequent instruction to a specified byte boundary by inserting NOOP (No Operation) instructions as padding.16 On arm64, the alignment value must be a power of 2, typically ranging from 8 to 2048 bytes.  
Importantly, PCALIGN also influences the alignment of the entire function. The function's entry point will be aligned to the largest PCALIGN value specified anywhere within that function.16 By default, arm64 functions are 16-byte aligned.  
When PCALIGN is used at the very beginning of a function, especially in conjunction with NOFRAME and NOSPLIT, it ensures that the function's starting address (and thus its first handwritten instruction) adheres to the specified alignment, without interference from any assembler-inserted prologue code.16 While PCALIGN primarily affects code layout rather than the stack frame size F, its common pairing with NOFRAME (which mandates F=0) means it's often seen in scenarios where standard stack frame management is deliberately bypassed.

### **5.4. Other textflag.h Flags**

Other flags defined in textflag.h serve various purposes but generally do not directly impact the calculation of F or A for a TEXT symbol 1:

* DUPOK (2): Allows multiple definitions of the symbol; the linker will choose one.  
* RODATA (8): Used with DATA and GLOBL directives to place data in a read-only section.  
* NOPTR (16): Used with DATA and GLOBL to indicate that the data contains no pointers, exempting it from garbage collector scanning.  
* WRAPPER (32): Marks the function as a wrapper, which affects recover behavior.  
* NEEDCTXT (64): Indicates the function is a closure and uses its incoming context register.

These flags modify aspects of the function's behavior or its interaction with the linker and runtime, but the core calculation of stack space (F) and argument block size (A) remains governed by the principles previously discussed, unless NOFRAME is used.

**Table 4: Key TEXT Flags and Their Impact on F and A**

| Flag | Value (from textflag.h) | Effect on F Calculation/Preamble | Effect on A Specification/Validation | Typical Use Case |
| :---- | :---- | :---- | :---- | :---- |
| NOSPLIT | 4 | Suppresses stack growth check preamble. F should still be calculated for local space. | A must be provided if NOSPLIT is *not* set. If NOSPLIT is set, A is still good practice for clarity and FP usage, even if not used for stack split checks. | Stack splitting code, small leaf functions, performance-critical code with known stack bounds. |
| NOFRAME | 512 | Suppresses standard frame setup (saving FP/LR, SP adjustment). F *must* be declared as $0. | A still defines incoming arguments. | Very small leaf functions, custom frame management. |
| PCALIGN | N/A (directive) | No direct effect on F. Affects code alignment of the function and subsequent instructions. | No direct effect on A. | Performance-critical functions requiring specific instruction alignment, often used with NOFRAME. |

## **6\. Architecture-Specific Considerations for Frame Computation (ABI0)**

The general principles for calculating F and A are common, but their specific realization, particularly concerning register saving and stack alignment, varies by architecture.

### **6.1. amd64**

* **Stack Growth:** The stack grows downwards, towards lower memory addresses.  
* **Typical ABI0 Frame Layout:** For a framed function (where F \> 0 and NOFRAME is not specified), the layout generally includes 4:  
  1. **Return PC:** 8 bytes, pushed by the hardware CALL instruction.  
  2. **Saved RBP (Caller's Frame Pointer):** 8 bytes. If F \> 0 and NOFRAME is not set, the Go assembler often automatically inserts instructions to save the caller's RBP onto the stack and then sets the current function's RBP to point to this location.7 This saved RBP is part of the function's frame F.  
  3. **Local Variables:** Space as needed, aligned.  
  4. **Outgoing Argument Space:** The maximum required by any function called by the current function. The hardware stack pointer RSP will point to the lowest address of this allocated frame after SUBQ $F, RSP is executed (or equivalent).  
* **Role of RBP:** When used, RBP serves as a stable frame pointer, allowing access to local variables and arguments at fixed, positive (for arguments, relative to old RBP) or negative (for locals, relative to current RBP) offsets. This aids in debugging and stack unwinding.7  
* **Stack Alignment:** RSP must be 16-byte aligned *before* a CALL instruction is executed.14 Since CALL pushes an 8-byte return address, RSP upon entry to a function is typically at an address (16\*N \+ 8). To restore 16-byte alignment before the current function makes its own calls, its total frame setup (represented by F, including the effect of saving RBP) must result in RSP being (16\*M \+ 8\) after its own RBP is saved and SP is adjusted by F, so that SP becomes 16M after its CALL pushes a return address. This often means F itself (the value subtracted from SP) needs to be a multiple of 16 bytes. For example, if SP is 16N+8 on entry, and 8 bytes are used for saving RBP, then the remaining part of F should be 16M to keep SP at 16K+8 before the SUBQ. Or, if F is the total subtracted, and SP\_entry is 16N+8, then F should be 16M so SP\_new \= SP\_entry \- F \= 16N+8 \- 16M \= 16P+8. The key is that SP before a CALL must be 16X.

### **6.2. arm64**

* **Stack Growth:** The stack grows downwards.  
* **Typical ABI0 Frame Layout:** For a framed, non-leaf function 4:  
  1. **Saved R29 (Caller's Frame Pointer) and R30 (Link Register):** Typically 16 bytes total. R30 (which holds the return address from the BL instruction) and R29 (the caller's frame pointer) are saved onto the stack. A common pattern is storing R30 at 0(RSP) (after RSP has been decremented by F) and R29 at \-8(RSP) relative to the new RSP, or more commonly, R30 at F-16(old\_SP\_base) and R29 at F-8(old\_SP\_base) before SP is updated, or R30 at 0(SP\_new) and R29 at 8(SP\_new) if SP points to the bottom of the saved pair. 4 indicates R30 at 0(RSP) and R29 at \-8(RSP) *after* RSP update, implying they are at the very bottom of the new frame. These 16 bytes contribute to F.  
  2. **Local Variables:** Space as needed, aligned.  
  3. **Outgoing Argument Space:** Maximum required by any callee. The hardware RSP points to the lowest address of the allocated frame. R29 is then typically set up to point to its own saved location or the base of the current frame.  
* **Role of R29 (FP) and R30 (LR):** R30 is the Link Register, automatically populated with the return address by the BL (Branch with Link) instruction. R29 is conventionally used as the Frame Pointer. Both are generally saved by non-leaf functions as part of their prologue.4  
* **Stack Alignment:** On arm64, RSP must be 16-byte aligned *at all times*.4 This is a strict architectural requirement. Consequently, the total frame size F must always be a multiple of 16 bytes. This often requires padding. The automatic function alignment to 16 bytes on arm64 also complements this.8

The automatic saving of RBP on amd64 and R29/R30 on arm64 for framed functions simplifies F calculation, as these are part of the standard contract for such functions. F must still account for the space they consume. The NOFRAME flag, by definition, bypasses this architecture-specific frame setup, placing full responsibility on the programmer. Alignment remains a primary driver for the final value of F, often forcing it to be larger than the sum of its logical components to satisfy architectural constraints.

## **7\. Summary of Frame Size Computation and Best Practices**

Calculating the frame size F and argument size A in Go assembly requires a methodical approach, considering the function's arguments, return values, local variables, calls to other functions, and architecture-specific ABI0 rules.

### **7.1. Recap of the Approach to F and A**

* **Calculating A (Argument Size):**  
  1. Identify all incoming arguments and their Go types.  
  2. Identify all stack-based return values and their Go types.  
  3. Determine the size and alignment requirement for each argument and stack-based return value.  
  4. Lay them out sequentially on the caller's stack, respecting alignment. The total size of this packed sequence is A.  
  * A \= Sum\_aligned(incoming\_args) \+ Sum\_aligned(stack\_based\_return\_slots)  
* **Calculating F (Frame Size):**  
  1. **Determine space for local variables:** Sum the sizes of all local variables, ensuring proper alignment for each and padding between them if necessary.  
  2. **Determine space for outgoing arguments:** Find the maximum argument block size (A value) required by any single function called by the current function. This space must also be appropriately aligned.  
  3. **Determine space for saved callee-saved registers:**  
     * Account for architecturally mandated saves for framed functions (e.g., RBP on amd64, R29/R30 on arm64 if not NOFRAME).  
     * Account for any other callee-saved registers (e.g., RBX on amd64, X19-X28 on arm64) that the current assembly function uses and needs to preserve across calls *it makes*.  
  4. **Sum contents:** Add the space from steps 1, 2, and 3\. Let this be F\_contents.  
  5. **Apply final stack alignment:** Adjust F\_contents upwards to the next multiple required by the architecture's stack alignment rules to get the final F.  
     * arm64: F must be a multiple of 16 bytes. So, F \= align(F\_contents, 16).  
     * amd64: F must be chosen such that SP is 16-byte aligned before any CALL. If SP is 16N+8 on entry, F is typically a multiple of 16\. So, F \= align(F\_contents, 16\) is a common outcome.  
  * F\_contents\_sum \= Size\_aligned(locals) \+ Max\_A\_of\_callees\_aligned \+ Size\_aligned(manually\_saved\_callee\_regs) \+ Size(architecture\_specific\_saved\_regs\_like\_BP\_LR\_FP\_if\_framed)  
  * F \= Align(F\_contents\_sum, ArchStackAlignmentRequirement)

### **7.2. Manual Verification and go vet**

Given the complexity and the potential for subtle errors, careful manual calculation is essential. For the argument size A, if a corresponding Go prototype for the assembly function exists, go vet can provide a valuable cross-check.1 No equivalent automated check for F is commonly available, heightening the need for meticulous manual calculation and adherence to the principles outlined.

### **7.3. Common Pitfalls**

* **Incorrect Outgoing Argument Space:** Allocating insufficient space for outgoing arguments (i.e., not using the maximum required by any callee).  
* **Stack Alignment Errors:** Forgetting to add padding to F to meet architectural alignment requirements (especially 16-byte alignment on arm64 at all times, or 16-byte pre-CALL alignment on amd64).  
* **Callee-Saved Register Mishandling:** Misunderstanding which registers are callee-saved under ABI0, or how architecturally significant registers like BP (amd64) or FP/LR (arm64) are handled by standard prologues versus needing manual saving.  
* **Incorrect A with NOSPLIT:** While some sources suggest A is "ignored" with NOSPLIT 8, it's crucial for argument access via FP. The primary rule is that A *must* be provided if NOSPLIT is *not* used.1 Best practice is to always specify A correctly.  
* **NOFRAME Misuse:** Using NOFRAME without setting F=0 in the TEXT directive (e.g., $0-A) is invalid.21

### **7.4. Consulting Official Documentation and Go Source**

This report synthesizes information from various sources to provide a precise specification. However, the Go language and its internal ABIs can evolve. The Go assembler documentation (go doc asm) is the primary official reference.1 For definitive examples and the most current implementation details, consulting the Go source code, particularly assembly files within the runtime and math/big packages 1, and the compiler's ABI implementation, can be instructive, albeit potentially complex.

The process of determining F and A is less about applying a single, simple formula and more about a detailed accounting process that respects numerous rules and conventions. While the lack of a single, exhaustive ABI0 specification document for assembly programmers can make this challenging, a systematic approach based on the components of argument blocks and stack frames, combined with an understanding of architectural constraints and TEXT flag semantics, enables the correct computation of these vital parameters. The best practice, especially concerning the NOSPLIT flag and argument size A, leans towards explicitness and correctness in declaration, as it aids clarity, tooling, and future maintenance, even if certain runtime paths might conditionally ignore parts of the metadata.

## **8\. Conclusion**

The precise computation of frame size (F) and argument size (A) in Go assembler's TEXT directive is a critical skill for low-level programming in Go. These parameters are fundamental to the correct functioning of assembly routines, ensuring proper stack management, interoperability with the Go runtime, and adherence to the stable ABI0.

The argument size, A, encompasses the total size of all incoming arguments and any caller-allocated space for stack-based return values, with each component's size and alignment meticulously accounted for. The go vet tool can aid in verifying A against a Go prototype.

The frame size, F, represents the stack space allocated by the function itself. Its calculation involves summing the space required for local variables, the maximum block of outgoing arguments for any function it calls, and any callee-saved registers that the function must preserve. Crucially, this sum must then be padded to meet strict architectural stack alignment rules—typically 16-byte alignment on arm64 at all times, and 16-byte alignment before CALL instructions on amd64. Flags like NOSPLIT and NOFRAME modify the assembler's default prologue generation and impose specific conditions on F and A.

While Go's internal ABI (ABIInternal) is evolving towards more register-based conventions, handwritten assembly typically targets the stable, stack-based ABI0. A thorough understanding of ABI0's stack layout, pseudo-register usage (FP and SP), and architecture-specific requirements (such as RBP handling on amd64 and R29/R30 on arm64) is essential. Although no single document exhaustively details every nuance for ABI0 frame computation, by systematically breaking down the components of F and A and applying the known rules and conventions, developers can achieve the necessary precision for robust and correct Go assembly code.

#### **Works cited**

1. A Quick Guide to Go's Assembler \- Debian Sources, accessed June 2, 2025, [https://sources.debian.org/data/main/g/golang/2%3A1.6-1/doc/asm.html](https://sources.debian.org/data/main/g/golang/2%3A1.6-1/doc/asm.html)  
2. Show HN: Go Plan9 Memo \- Hacker News, accessed June 2, 2025, [https://news.ycombinator.com/item?id=41879854](https://news.ycombinator.com/item?id=41879854)  
3. funcdata.h \- \- The Go Programming Language, accessed June 2, 2025, [https://go.dev/src/runtime/funcdata.h](https://go.dev/src/runtime/funcdata.h)  
4. calling convention \- \- The Go Programming Language, accessed June 2, 2025, [https://tip.golang.org/src/cmd/compile/abi-internal](https://tip.golang.org/src/cmd/compile/abi-internal)  
5. Hooking Go from Rust \- Hitchhiker's Guide to the Go-laxy \- MetalBear, accessed June 2, 2025, [https://metalbear.co/blog/hooking-go-from-rust-hitchhikers-guide-to-the-go-laxy/](https://metalbear.co/blog/hooking-go-from-rust-hitchhikers-guide-to-the-go-laxy/)  
6. RISC-V Bytes: Go 1.19's Register-Based Calling Convention \- Daniel Mangum, accessed June 2, 2025, [https://danielmangum.com/posts/risc-v-bytes-go-1-19-register-calling/](https://danielmangum.com/posts/risc-v-bytes-go-1-19-register-calling/)  
7. The Go low-level calling convention on x86-64 · dr knz @ work, accessed June 2, 2025, [https://dr-knz.net/go-calling-convention-x86-64.html](https://dr-knz.net/go-calling-convention-x86-64.html)  
8. Go Assembly on the arm64 \- Symbol Crash, accessed June 2, 2025, [https://www.symbolcrash.com/2021/03/02/go-assembly-on-the-arm64/](https://www.symbolcrash.com/2021/03/02/go-assembly-on-the-arm64/)  
9. Go 汇编器速成指南| Go 中文档集, accessed June 2, 2025, [https://before80.github.io/go\_docs/docs/AQuickGuideToGosAssembler/](https://before80.github.io/go_docs/docs/AQuickGuideToGosAssembler/)  
10. Go Assembly and ABI \- chikaku \- 且听风吟, accessed June 2, 2025, [https://chenbc.xlog.app/go-asm-abi](https://chenbc.xlog.app/go-asm-abi)  
11. go/src/cmd/compile/abi-internal.md at master · golang/go · GitHub, accessed June 2, 2025, [https://github.com/golang/go/blob/master/src/cmd/compile/abi-internal.md](https://github.com/golang/go/blob/master/src/cmd/compile/abi-internal.md)  
12. Memory Layouts \- Go 101, accessed June 2, 2025, [https://go101.org/article/memory-layout.html](https://go101.org/article/memory-layout.html)  
13. A Quick Guide to Go's Assembler \- The Go Programming Language, accessed June 2, 2025, [https://go.dev/doc/asm](https://go.dev/doc/asm)  
14. Can someone explain what stack alignment is and why its important \- Reddit, accessed June 2, 2025, [https://www.reddit.com/r/Assembly\_language/comments/10zpojy/can\_someone\_explain\_what\_stack\_alignment\_is\_and/](https://www.reddit.com/r/Assembly_language/comments/10zpojy/can_someone_explain_what_stack_alignment_is_and/)  
15. Go arm64 Function Call Assembly \- Felix Geisendörfer, accessed June 2, 2025, [https://blog.felixge.de/go-arm64-function-call-assembly/](https://blog.felixge.de/go-arm64-function-call-assembly/)  
16. Package arm64 \- The Go Programming Language, accessed June 2, 2025, [https://golang.google.cn/cmd/internal/obj/arm64/](https://golang.google.cn/cmd/internal/obj/arm64/)  
17. Allowed to use callee-saved registers without repercussions? : r/Compilers \- Reddit, accessed June 2, 2025, [https://www.reddit.com/r/Compilers/comments/13xcp7x/allowed\_to\_use\_calleesaved\_registers\_without/](https://www.reddit.com/r/Compilers/comments/13xcp7x/allowed_to_use_calleesaved_registers_without/)  
18. Procedure Call Standard \- Learn the architecture \- A64 Instruction Set Architecture Guide, accessed June 2, 2025, [https://developer.arm.com/documentation/102374/latest/Procedure-Call-Standard](https://developer.arm.com/documentation/102374/latest/Procedure-Call-Standard)  
19. What registers to save in the ARM C calling convention? \- Stack Overflow, accessed June 2, 2025, [https://stackoverflow.com/questions/261419/what-registers-to-save-in-the-arm-c-calling-convention](https://stackoverflow.com/questions/261419/what-registers-to-save-in-the-arm-c-calling-convention)  
20. Proposal: Register-based Go calling convention, accessed June 2, 2025, [https://go.googlesource.com/proposal/+/refs/changes/78/248178/1/design/40724-register-calling.md](https://go.googlesource.com/proposal/+/refs/changes/78/248178/1/design/40724-register-calling.md)  
21. textflag.h \- \- The Go Programming Language, accessed June 2, 2025, [https://go.dev/src/runtime/textflag.h](https://go.dev/src/runtime/textflag.h)  
22. src/runtime/sys\_plan9\_arm.s · go1.12.1 · Martin Stiemerling / Go \- GitLab, accessed June 2, 2025, [https://code.fbi.h-da.de/m.stiemerling/go/-/blob/go1.12.1/src/runtime/sys\_plan9\_arm.s](https://code.fbi.h-da.de/m.stiemerling/go/-/blob/go1.12.1/src/runtime/sys_plan9_arm.s)
