document.addEventListener('DOMContentLoaded', () => {
    // 1. Initialize Code Highlighting (Highlight.js)
    hljs.highlightAll();

    // 2. Smooth Scrolling & Active Link Sidebar Update
    const sections = document.querySelectorAll('section');
    const navLinks = document.querySelectorAll('.sidebar nav ul li a');

    // Add click event to scroll smoothly and bypass default anchor jumping
    navLinks.forEach(link => {
        link.addEventListener('click', function(e) {
            e.preventDefault();
            const targetId = this.getAttribute('href').substring(1);
            const targetSection = document.getElementById(targetId);
            
            if(targetSection) {
                window.scrollTo({
                    top: targetSection.offsetTop - 50, // offset for some breathing room
                    behavior: 'smooth'
                });
            }
        });
    });

    // Update active class on scroll
    window.addEventListener('scroll', () => {
        let current = '';

        sections.forEach(section => {
            const sectionTop = section.offsetTop;
            // When we scroll past the top of the section (with offset)
            if (window.scrollY >= (sectionTop - 150)) {
                current = section.getAttribute('id');
            }
        });

        navLinks.forEach(link => {
            link.classList.remove('active');
            if (current && link.getAttribute('href').includes(current)) {
                link.classList.add('active');
            }
        });
    });

    // 3. Copy to Clipboard Functionality
    const copyButtons = document.querySelectorAll('.copy-btn');
    
    copyButtons.forEach(button => {
        button.addEventListener('click', () => {
            // Find the <code> element inside the related <pre> tag
            const codeBlock = button.parentElement.nextElementSibling.querySelector('code');
            const codeText = codeBlock.innerText;

            // Copy to clipboard
            navigator.clipboard.writeText(codeText).then(() => {
                // UI feedback
                const originalText = button.innerText;
                button.innerText = '¡Copiado!';
                button.style.background = '#10b981'; // Success green color
                button.style.borderColor = '#10b981';
                button.style.color = '#fff';
                button.style.boxShadow = '0 0 10px rgba(16, 185, 129, 0.4)';
                
                // Reset button after 2 seconds
                setTimeout(() => {
                    button.innerText = originalText;
                    button.style.background = '';
                    button.style.borderColor = '';
                    button.style.color = '';
                    button.style.boxShadow = '';
                }, 2000);
            }).catch(err => {
                console.error('Failed to copy text: ', err);
            });
        });
    });
});
