.text
dragon:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
.Lbb1:
	jmp .Lbb1
.type dragon, @function
.size dragon, .-dragon
/* end function dragon */

.section .note.GNU-stack,"",@progbits
