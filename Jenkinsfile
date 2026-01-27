pipeline {
  agent any
  environment {
    GO_VERSION = "1.23"
    WORKDIR    = "source"
    IMAGE_REPO = "ghcr.io/${env.GITHUB_REPO ?: 'example/xdp47'}"
  }
  stages {
    stage('Checkout') {
      steps { checkout scm }
    }
    stage('GoFmt') {
      steps {
        sh """
          cd ${WORKDIR}
          FMT_DIFF=\$(gofmt -l .)
          if [ -n "\$FMT_DIFF" ]; then
            echo "gofmt needed on:"
            echo "\$FMT_DIFF"
            exit 1
          fi
        """
      }
    }
    stage('Lint') {
      steps {
        sh """
          cd ${WORKDIR}
          if command -v golangci-lint >/dev/null 2>&1; then
            golangci-lint run ./...
          else
            echo "golangci-lint not installed; skipping" >&2
          fi
        """
      }
    }
    stage('Unit Tests') {
      steps {
        sh """
          cd ${WORKDIR}
          GOCACHE="${WORKDIR}/.gocache" go test ./...
        """
      }
    }
    stage('DB Migrations Check') {
      when { expression { return env.TEST_PG_URL?.trim() } }
      steps {
        sh """
          cd ${WORKDIR}
          GOCACHE="${WORKDIR}/.gocache" TEST_PG_URL="${TEST_PG_URL}" go test ./internal/db -run TestMigrationsApply -count=1
        """
      }
    }
    stage('SAST') {
      steps { sh "cd ${WORKDIR} && gosec -exclude=G404 ./..." }
    }
    stage('Build Images') {
      steps {
        sh """
          docker build -f ${WORKDIR}/docker/control/Dockerfile -t ${IMAGE_REPO}-control:${env.BUILD_NUMBER} ${WORKDIR}
          docker build -f ${WORKDIR}/docker/agent/Dockerfile   -t ${IMAGE_REPO}-agent:${env.BUILD_NUMBER} ${WORKDIR}
          docker build -f ${WORKDIR}/docker/app/Dockerfile     -t ${IMAGE_REPO}-demoapp:${env.BUILD_NUMBER} ${WORKDIR}
        """
      }
    }
    stage('Scan Images') {
      steps {
        sh """
          trivy image --exit-code 1 --severity CRITICAL,HIGH ${IMAGE_REPO}-control:${env.BUILD_NUMBER}
          trivy image --exit-code 1 --severity CRITICAL,HIGH ${IMAGE_REPO}-agent:${env.BUILD_NUMBER}
          trivy image --exit-code 1 --severity CRITICAL,HIGH ${IMAGE_REPO}-demoapp:${env.BUILD_NUMBER}
        """
      }
    }
    stage('Push') {
      when { branch 'main' }
      steps {
        sh """
          if [ -n "\${GHCR_TOKEN}" ]; then
            echo "\${GHCR_TOKEN}" | docker login ghcr.io -u "\${GHCR_USERNAME:-github-user}" --password-stdin
          fi
          docker push ${IMAGE_REPO}-control:${env.BUILD_NUMBER}
          docker push ${IMAGE_REPO}-agent:${env.BUILD_NUMBER}
          docker push ${IMAGE_REPO}-demoapp:${env.BUILD_NUMBER}
        """
      }
    }
    stage('Deploy to K8s (Helm)') {
      when { branch 'main' }
      steps {
        sh """
          EXTRA_HELM_ARGS=""
          if [ -n "\${XDP47_DB_URL}" ]; then
            EXTRA_HELM_ARGS="\${EXTRA_HELM_ARGS} --set control.env.dbURL=\${XDP47_DB_URL}"
          fi
          if [ -n "\${XDP47_AGENT_TOKEN}" ]; then
            EXTRA_HELM_ARGS="\${EXTRA_HELM_ARGS} --set control.env.agentToken=\${XDP47_AGENT_TOKEN} --set agent.env.agentToken=\${XDP47_AGENT_TOKEN}"
          fi
          helm upgrade --install xdp47-prod ${WORKDIR}/deploy/helm/xdp47 \
            --namespace xdp47-prod --create-namespace --wait --timeout 5m \
            --values ${WORKDIR}/deploy/helm/xdp47/values-prod.yaml \
            --set control.image=${IMAGE_REPO}-control:${env.BUILD_NUMBER} \
            --set agent.image=${IMAGE_REPO}-agent:${env.BUILD_NUMBER} \
            \${EXTRA_HELM_ARGS}
        """
      }
    }
  }
}
