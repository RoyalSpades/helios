package com.example.worker;

import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;
import org.springframework.context.annotation.Bean;
import org.springframework.web.reactive.function.client.WebClient;
import reactor.core.publisher.Flux;
import reactor.core.publisher.Mono;

import java.time.Duration;
import java.util.List;
import java.util.Map;

@SpringBootApplication
public class WorkerApplication {

    public static void main(String[] args) {
        SpringApplication.run(WorkerApplication.class, args);
    }

    @Bean
    WebClient heliosClient() {
        String base = System.getenv().getOrDefault("HELIOS_BASE_URL", "http://localhost:8081");
        return WebClient.builder().baseUrl(base).build();
    }

    @Bean
    public org.springframework.boot.CommandLineRunner run(WebClient client) {
        return args -> {
            // Simulate a long-polling lease loop
            Flux.interval(Duration.ofSeconds(2))
                    .flatMap(tick -> lease(client).flatMapMany(list -> Flux.fromIterable(list)))
                    .flatMap(job -> handleJob(client, job).onErrorResume(e -> fail(client, job, e.getMessage()).then(Mono.empty())))
                    .subscribe();
        };
    }

    Mono<List<Map<String,Object>>> lease(WebClient client) {
        return client.post()
                .uri("/v1/worker/lease")
                .retrieve()
                .bodyToMono(Map.class)
                .map(map -> (List<Map<String,Object>>) map.getOrDefault("jobs", List.of()));
    }

    Mono<Void> handleJob(WebClient client, Map<String,Object> job) {
        // TODO: do actual work; must be idempotent.
        return client.post().uri("/v1/worker/ack").retrieve().bodyToMono(String.class).then();
    }

    Mono<Void> fail(WebClient client, Map<String,Object> job, String err) {
        return client.post().uri("/v1/worker/fail").retrieve().bodyToMono(String.class).then();
    }
}
