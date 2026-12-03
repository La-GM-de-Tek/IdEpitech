FROM node:22-alpine
WORKDIR /app

RUN apk add --no-cache git

COPY package.json package-lock.json ./
RUN npm ci

COPY . .

ARG PROJECTS_REPO=https://github.com/La-GM-de-Tek/IdEpitech-projects.git
ARG PROJECTS_REF=5b5f628272e40c29dd34b9e998d2f9fcdb4c3d77
RUN if [ -z "$(ls -A src/projects 2>/dev/null)" ]; then \
      git init -q src/projects && \
      git -C src/projects fetch -q --depth 1 "$PROJECTS_REPO" "$PROJECTS_REF" && \
      git -C src/projects checkout -q FETCH_HEAD && \
      rm -rf src/projects/.git; \
    fi

RUN npm run build

EXPOSE 3000
CMD ["npm", "run", "preview", "--", "--host", "0.0.0.0", "--port", "3000"]
