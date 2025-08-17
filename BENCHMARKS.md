# Go Expert Challenge - Rate Limiter Benchmarks

Resultados dos testes de carga realizados com o [Grafana k6](https://k6.io/) para avaliar o comportamento da solução desenvolvida sob pressão. Em todos os casos, a aplicação estava disponível a partir de um container Docker respondendo na porta `8080` e o k6 foi executado a partir de outro container.

## Hardware

- **CPU**: 12th Gen Intel® Core™ i5-12450H × 12
- **RAM**: 16GB DDR4
- **OS**: Arch Linux
- **Runtime**: Docker (alpine)

## Smoke test

Teste com fim de validar se o serviço está respondendo corretamente.

- **Target**: 5 usuários
- **Duração**: 1 minuto

Comando para execução:

```sh
make test_k6_smoke
```

### Resultado

```plaintext
K6_WEB_DASHBOARD=true K6_WEB_DASHBOARD_EXPORT=scripts/k6/smoke-test-report.html k6 run scripts/k6/smoke.test.js

         /\      Grafana   /‾‾/  
    /\  /  \     |\  __   /  /   
   /  \/    \    | |/ /  /   ‾‾\ 
  /          \   |   (  |  (‾)  |
 / __________ \  |_|\_\  \_____/ 

     execution: local
        script: /scripts/smoke/smoke.test.js
 web dashboard: http://127.0.0.1:5665
        output: -

     scenarios: (100.00%) 1 scenario, 5 max VUs, 1m30s max duration (incl. graceful stop):
              * default: 5 looping VUs for 1m0s (gracefulStop: 30s)



  █ THRESHOLDS 

    http_req_duration{status:200}
    ✓ 'max>=0' max=1.86ms

    http_req_duration{status:429}
    ✓ 'max>=0' max=9.04ms

    http_req_duration{status:500}
    ✓ 'max>=0' max=0s


  █ TOTAL RESULTS 

    HTTP
    http_req_duration..............: min=91.2µs   med=387.38µs avg=416.06µs p(90)=609.98µs p(95)=735.44µs max=9.04ms  count=621148
      { expected_response:true }...: min=160.49µs med=434.17µs avg=463.35µs p(90)=683.73µs p(95)=774.93µs max=1.86ms  count=90    
      { status:200 }...............: min=160.49µs med=434.17µs avg=463.35µs p(90)=683.73µs p(95)=774.93µs max=1.86ms  count=90    
      { status:429 }...............: min=91.2µs   med=387.38µs avg=416.05µs p(90)=609.96µs p(95)=735.42µs max=9.04ms  count=621058
      { status:500 }...............: min=0s       med=0s       avg=0s       p(90)=0s       p(95)=0s       max=0s      count=0     
    http_req_failed................: 99.98% 621058 out of 621148
    http_reqs......................: 621148 10352.122276/s

    EXECUTION
    iteration_duration.............: min=264.45µs med=926.02µs avg=953.3µs  p(90)=1.34ms   p(95)=1.55ms   max=12.89ms count=310574
    iterations.....................: 310574 5176.061138/s
    vus............................: 5      min=5                max=5
    vus_max........................: 5      min=5                max=5

    NETWORK
    data_received..................: 164 MB 2.7 MB/s
    data_sent......................: 55 MB  911 kB/s




running (1m00.0s), 0/5 VUs, 310574 complete and 0 interrupted iterations
default ✓ [======================================] 5 VUs  1m0s
```

## Stress test

Teste com fim de validar se o serviço está respondendo corretamente sob pressão.

- Stage 1:
    - **Target**: 200 usuários
    - **Duração**: 10 minutos
- Stage 2:
    - **Target**: 200 usuários
    - **Duração**: 30 minutos
- Stage 3:
    - **Target**: 0 usuários
    - **Duração**: 5 minutos

Comando para execução:

```sh
make test_k6_stress
```

### Resultado

```plaintext
K6_WEB_DASHBOARD=true K6_WEB_DASHBOARD_EXPORT=scripts/k6/stress/stress-test-report.html k6 run scripts/k6/stress/stress.test.js

          /\      |‾‾| /‾‾/   /‾‾/   
     /\  /  \     |  |/  /   /  /    
    /  \/    \    |     (   /   ‾‾\  
   /          \   |  |\  \ |  (‾)  | 
  / __________ \  |__| \__\ \_____/ .io

     execution: local
        script: scripts/k6/stress/stress.test.js
 web dashboard: http://127.0.0.1:5665
        output: -

     scenarios: (100.00%) 1 scenario, 200 max VUs, 45m30s max duration (incl. graceful stop):
              * default: Up to 200 looping VUs for 45m0s over 3 stages (gracefulRampDown: 30s, gracefulStop: 30s)


     data_received..................: 231 MB 86 kB/s
     data_sent......................: 82 MB  30 kB/s
     http_req_blocked...............: min=470ns    med=1.57µs   avg=1.89µs   p(90)=2.71µs   p(95)=3.22µs   max=30.24ms count=899092
     http_req_connecting............: min=0s       med=0s       avg=53ns     p(90)=0s       p(95)=0s       max=30.2ms  count=899092
     http_req_duration..............: min=156.46µs med=449.96µs avg=518.1µs  p(90)=870.27µs p(95)=1.04ms   max=38.66ms count=899092
       { expected_response:true }...: min=195.84µs med=509.64µs avg=572.93µs p(90)=959.18µs p(95)=1.13ms   max=38.66ms count=273695
     ✓ { status:200 }...............: min=195.84µs med=509.64µs avg=572.93µs p(90)=959.18µs p(95)=1.13ms   max=38.66ms count=273695
     ✓ { status:429 }...............: min=156.46µs med=430.37µs avg=494.1µs  p(90)=819.84µs p(95)=995.28µs max=37.89ms count=625397
     ✓ { status:500 }...............: min=0s       med=0s       avg=0s       p(90)=0s       p(95)=0s       max=0s      count=0     
     http_req_failed................: 69.55% ✓ 625397     ✗ 273695
     http_req_receiving.............: min=6.31µs   med=20.53µs  avg=22.51µs  p(90)=29.42µs  p(95)=36.21µs  max=3.2ms   count=899092
     http_req_sending...............: min=2.82µs   med=6.94µs   avg=7.99µs   p(90)=11.02µs  p(95)=14.04µs  max=2.07ms  count=899092
     http_req_tls_handshaking.......: min=0s       med=0s       avg=0s       p(90)=0s       p(95)=0s       max=0s      count=899092
     http_req_waiting...............: min=137.2µs  med=418.01µs avg=487.59µs p(90)=837.05µs p(95)=1.01ms   max=38.62ms count=899092
     http_reqs......................: 899092 332.971322/s
     iteration_duration.............: min=1s       med=1s       avg=1s       p(90)=1s       p(95)=1s       max=1.03s   count=449546
     iterations.....................: 449546 166.485661/s
     vus............................: 1      min=1        max=200 
     vus_max........................: 200    min=200      max=200 


running (45m00.2s), 000/200 VUs, 449546 complete and 0 interrupted iterations
default ✓ [======================================] 000/200 VUs  45m0s
```
