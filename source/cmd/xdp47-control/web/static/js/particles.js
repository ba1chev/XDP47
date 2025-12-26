export function attachParticles(canvasId='particle-canvas', opts={}) {
  const canvas = document.getElementById(canvasId);
  if(!canvas) return;
  const ctx = canvas.getContext('2d');
  const particles = [];
  const numParticles = opts.numParticles || 120;
  const maxDistance = opts.maxDistance || 120;
  const repelForce = opts.repelForce || 5.0;
  const friction = opts.friction || 0.88;
  const separationDistance = opts.separationDistance || 100;
  const separationForce = opts.separationForce || 0.4;
  let mouseX = null, mouseY = null;
  function resize(){
    canvas.width = window.innerWidth;
    canvas.height = window.innerHeight;
  }
  resize();
  window.addEventListener('resize', resize);
  for(let i=0; i < numParticles; i++){
    particles.push({
      x: Math.random() * canvas.width,
      y: Math.random() * canvas.height,
      vx: (Math.random() - 0.5) * 2.0,
      vy: (Math.random() - 0.5) * 2.0,
      size: 0.5 + Math.random() * 0.5
    });
  }
  window.addEventListener('mousemove', e => {
    const rect = canvas.getBoundingClientRect();
    mouseX = e.clientX - rect.left;
    mouseY = e.clientY - rect.top;
  });
  window.addEventListener('mouseout', () => { mouseX = null; mouseY = null; });
  function update(){
    ctx.clearRect(0,0,canvas.width,canvas.height);
    for (let i = 0; i < particles.length; i++) {
      const p = particles[i];
      for (let j = 0; j < particles.length; j++) {
        if (i === j) continue;
        const q = particles[j];
        const dx2 = p.x - q.x;
        const dy2 = p.y - q.y;
        const dist2 = Math.sqrt(dx2 * dx2 + dy2 * dy2);
        if (dist2 > 0 && dist2 < separationDistance) {
          const force2 = (separationDistance - dist2) / separationDistance * separationForce;
          p.vx += (dx2 / dist2) * force2;
          p.vy += (dy2 / dist2) * force2;
        }
      }
    }
    for(const p of particles){
      if(mouseX !== null && mouseY !== null){
        const dx = p.x - mouseX;
        const dy = p.y - mouseY;
        const dist = Math.sqrt(dx*dx + dy*dy);
        if(dist < maxDistance && dist > 0){
          const force = Math.max(0, (maxDistance - dist) / maxDistance) * repelForce;
          p.vx += (dx / dist) * force;
          p.vy += (dy / dist) * force;
        }
      }
      p.x += p.vx;
      p.y += p.vy;
      p.vx *= friction;
      p.vy *= friction;
      p.vx += (Math.random() - 0.5) * 0.5;
      p.vy += (Math.random() - 0.5) * 0.5;
      if(p.x > canvas.width) p.x = 0;
      if(p.x < 0) p.x = canvas.width;
      if(p.y > canvas.height) p.y = 0;
      if(p.y < 0) p.y = canvas.height;
      ctx.beginPath();
      ctx.arc(p.x,p.y,p.size,0,Math.PI*2);
      ctx.fillStyle = 'rgba(255,255,255,0.4)';
      ctx.fill();
    }
    requestAnimationFrame(update);
  }
  update();
}
